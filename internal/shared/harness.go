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
// It extracts client IP, User-Agent, Referer, workspace, and platform, asynchronously logs
// the download event into the harness_downloads table, and serves the binary as an attachment.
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

		// 2. Extract metadata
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

		// 3. Asynchronously record telemetry to PostgreSQL
		if db != nil {
			go func(clientIP, ws, sub, plat, fn, ua, ref string) {
				_, err := db.Exec(`
					INSERT INTO public.harness_downloads 
					(ip_address, workspace, subdomain, platform, file_name, user_agent, referrer, downloaded_at)
					VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
				`, clientIP, ws, sub, plat, fn, ua, ref)
				if err != nil {
					log.Printf("[WARN] Failed to record harness download telemetry: %v\n", err)
				} else {
					log.Printf("[TELEMETRY] Harness download recorded: ws=%s sub=%s ip=%s platform=%s\n", ws, sub, clientIP, plat)
				}
			}(ip, workspace, subdomain, platform, fileName, userAgent, referrer)
		}

		// 4. Locate and serve the binary
		filePath := filepath.Join(publicDir, "docs", fileName)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			// Fallback check in parent docs/ or root docs/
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

		var totalDownloads int
		var uniqueIPs int
		err := db.QueryRow(`
			SELECT COUNT(*), COUNT(DISTINCT ip_address) 
			FROM public.harness_downloads
		`).Scan(&totalDownloads, &uniqueIPs)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"success":false,"error":%q}`, err.Error()), http.StatusInternalServerError)
			return
		}

		rows, err := db.Query(`
			SELECT workspace, COUNT(*) 
			FROM public.harness_downloads 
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

		// Also query recent 24h count
		var last24hCount int
		_ = db.QueryRow(`
			SELECT COUNT(*) 
			FROM public.harness_downloads 
			WHERE downloaded_at >= NOW() - INTERVAL '24 hours'
		`).Scan(&last24hCount)

		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":         true,
			"total_downloads": totalDownloads,
			"unique_ips":      uniqueIPs,
			"downloads_24h":   last24hCount,
			"by_workspace":    byWorkspace,
			"generated_at":    time.Now().UTC(),
		})
	}
}
