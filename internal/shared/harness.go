package shared

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// HandleHarnessDownload handles the tracking and serving of the desktop harness installer.
// It extracts client IP, country, city, User-Agent, Referer, workspace, and platform.
// A 15-minute cooldown per IP prevents repeat clicks from inflating verified metrics.
func HandleHarnessDownload(db *sql.DB, publicDir string, defaultWorkspace string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		EnableCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// 1. Extract client IP
		ip := r.Header.Get("CF-Connecting-IP")
		if ip == "" {
			ip = r.Header.Get("X-Forwarded-For")
		}
		if ip == "" {
			ip = r.Header.Get("X-Real-IP")
		}
		if ip == "" {
			ip = r.RemoteAddr
			if host, _, err := net.SplitHostPort(ip); err == nil {
				ip = host
			}
		} else {
			parts := strings.Split(ip, ",")
			ip = strings.TrimSpace(parts[0])
		}

		// 2. Extract geographic location from headers
		country := strings.TrimSpace(r.Header.Get("CF-IPCountry"))
		if country == "" {
			country = strings.TrimSpace(r.Header.Get("X-Vercel-IP-Country"))
		}
		city := strings.TrimSpace(r.Header.Get("CF-IPCity"))
		if city == "" {
			city = strings.TrimSpace(r.Header.Get("X-Vercel-IP-City"))
		}

		// 3. Extract metadata
		workspace := strings.TrimSpace(r.URL.Query().Get("workspace"))
		if workspace == "" {
			workspace = defaultWorkspace
		}
		subdomain := strings.TrimSpace(r.URL.Query().Get("subdomain"))
		platform := strings.TrimSpace(r.URL.Query().Get("platform"))
		if platform == "" {
			platform = "mac"
		}
		userAgent := r.UserAgent()
		referrer := r.Referer()
		fileName := "Hayagriva-Setup-v2.4.dmg"

		// 4. Asynchronously record telemetry with 15-minute cooldown check
		if db != nil {
			go func(clientIP, ws, sub, plat, fn, ua, ref, ctry, cty string) {
				// Check if this IP downloaded this file within the last 15 minutes
				var recentCount int
				_ = db.QueryRow(`
					SELECT COUNT(*) 
					FROM public.harness_downloads 
					WHERE ip_address = $1 
					  AND file_name = $2 
					  AND is_repeat = false
					  AND downloaded_at >= NOW() - INTERVAL '15 minutes'
				`, clientIP, fn).Scan(&recentCount)

				isRepeat := recentCount > 0

				_, err := db.Exec(`
					INSERT INTO public.harness_downloads 
					(ip_address, workspace, subdomain, platform, file_name, user_agent, referrer, country, city, is_repeat, downloaded_at)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
				`, clientIP, ws, sub, plat, fn, ua, ref, ctry, cty, isRepeat)
				if err != nil {
					log.Printf("[WARN] Failed to record harness download telemetry: %v\n", err)
				} else {
					log.Printf("[TELEMETRY] Harness download logged: ws=%s sub=%s ip=%s repeat=%t country=%s\n", ws, sub, clientIP, isRepeat, ctry)
				}
			}(ip, workspace, subdomain, platform, fileName, userAgent, referrer, country, city)
		}

		// 5. Locate and serve the binary
		filePath := filepath.Join(publicDir, "docs", fileName)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			altPath := filepath.Join("docs", fileName)
			if _, err2 := os.Stat(altPath); err2 == nil {
				filePath = altPath
			} else {
				http.Error(w, "Installer package not found", http.StatusNotFound)
				return
			}
		}

		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
		w.Header().Set("Content-Type", "application/x-apple-diskimage")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		http.ServeFile(StaticResponseWriter{ResponseWriter: w}, r, filePath)
	}
}

// HandleHarnessStats returns aggregate download analytics for financier and investor decks.
func HandleHarnessStats(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		EnableCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache, no-store")

		if db == nil {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error":   "database connection not available",
			})
			return
		}

		// 1. Verified downloads (excluding 15m duplicate clicks) and unique IPs
		var verifiedDownloads int
		var totalRawAttempts int
		var uniqueIPs int
		var repeatAttempts int
		err := db.QueryRow(`
			SELECT 
				COUNT(*) FILTER (WHERE is_repeat = false),
				COUNT(*),
				COUNT(DISTINCT ip_address),
				COUNT(*) FILTER (WHERE is_repeat = true)
			FROM public.harness_downloads
		`).Scan(&verifiedDownloads, &totalRawAttempts, &uniqueIPs, &repeatAttempts)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"success":false,"error":%q}`, err.Error()), http.StatusInternalServerError)
			return
		}

		// 2. Breakdown by workspace
		rows, err := db.Query(`
			SELECT workspace, COUNT(*) 
			FROM public.harness_downloads 
			WHERE is_repeat = false
			GROUP BY workspace 
			ORDER BY COUNT(*) DESC
		`)
		byWorkspace := make(map[string]int)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var ws string
				var count int
				if err := rows.Scan(&ws, &count); err == nil {
					byWorkspace[ws] = count
				}
			}
		}

		// 3. Breakdown by country
		countryRows, err := db.Query(`
			SELECT COALESCE(NULLIF(country, ''), 'Unknown'), COUNT(*) 
			FROM public.harness_downloads 
			WHERE is_repeat = false
			GROUP BY country 
			ORDER BY COUNT(*) DESC
		`)
		byCountry := make(map[string]int)
		if err == nil {
			defer countryRows.Close()
			for countryRows.Next() {
				var ctry string
				var count int
				if err := countryRows.Scan(&ctry, &count); err == nil {
					byCountry[ctry] = count
				}
			}
		}

		// 4. Downloads in last 24h
		var last24hCount int
		_ = db.QueryRow(`
			SELECT COUNT(*) 
			FROM public.harness_downloads 
			WHERE is_repeat = false 
			  AND downloaded_at >= NOW() - INTERVAL '24 hours'
		`).Scan(&last24hCount)

		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":             true,
			"verified_downloads":  verifiedDownloads,
			"unique_practitioners": uniqueIPs,
			"raw_click_attempts":  totalRawAttempts,
			"repeat_clicks":       repeatAttempts,
			"downloads_24h":       last24hCount,
			"by_workspace":        byWorkspace,
			"by_country":          byCountry,
			"generated_at":        time.Now().UTC(),
		})
	}
}
