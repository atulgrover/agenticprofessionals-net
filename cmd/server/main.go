package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/atulgrover/agenticprofessionals-net/internal/home"
	"github.com/atulgrover/agenticprofessionals-net/internal/ibc"
	"github.com/atulgrover/agenticprofessionals-net/internal/shared"
)

// MultiHostRouter directs incoming requests to the appropriate domain handler
// based on the HTTP Host header, PRIMARY_DOMAIN env var, or custom override headers/parameters.
type MultiHostRouter struct {
	app           http.Handler
	pro           http.Handler
	spaces        http.Handler
	practitioners http.Handler
	investors     http.Handler
	creditors     http.Handler
	debtors       http.Handler
	primaryDomain string
}

func (m *MultiHostRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. Direct portal path switchers
	switch r.URL.Path {
	case "/pro", "/pro/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "pro", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/app", "/app/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "app", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/space", "/space/", "/spaces", "/spaces/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "space", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/practitioners-portal", "/practitioners-portal/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "practitioners", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/investors-portal", "/investors-portal/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "investors", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/creditors-portal", "/creditors-portal/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "creditors", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/debtors-portal", "/debtors-portal/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "debtors", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}

	// 2. URL Query parameter override (?domain=app|pro|space|practitioners|investors|creditors|debtors)
	if q := r.URL.Query().Get("domain"); q != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "ap_portal",
			Value:    q,
			Path:     "/",
			MaxAge:   86400 * 30,
			SameSite: http.SameSiteLaxMode,
		})
		host = q
	}

	// 3. Reverse proxy / cloud header inspection
	if xh := r.Header.Get("X-Forwarded-Host"); xh != "" {
		if h, _, err := net.SplitHostPort(xh); err == nil {
			host = h
		} else {
			host = xh
		}
	}
	if xs := r.Header.Get("X-Subdomain"); xs != "" {
		host = xs
	}

	host = strings.ToLower(host)

	// 4. Explicit domain/subdomain detection
	isExplicitHost := strings.Contains(host, "hayagriva.pro") || host == "pro" ||
		strings.Contains(host, "hayagriva.space") || host == "space" || host == "spaces" ||
		strings.HasPrefix(host, "practitioners.") || host == "practitioners" ||
		strings.HasPrefix(host, "investors.") || host == "investors" ||
		strings.HasPrefix(host, "creditors.") || host == "creditors" ||
		strings.HasPrefix(host, "debtors.") || host == "debtors" ||
		host == "hayagriva.app" || host == "www.hayagriva.app" || host == "app"

	if !isExplicitHost {
		if c, err := r.Cookie("ap_portal"); err == nil && c.Value != "" {
			host = strings.ToLower(c.Value)
		} else if m.primaryDomain != "" {
			host = m.primaryDomain
		}
	}

	// 5. Domain Dispatch:
	switch {
	case strings.Contains(host, "hayagriva.pro") || host == "pro":
		m.pro.ServeHTTP(w, r)
	case strings.Contains(host, "hayagriva.space") || host == "space" || host == "spaces":
		m.spaces.ServeHTTP(w, r)
	case strings.HasPrefix(host, "practitioners.") || host == "practitioners":
		m.practitioners.ServeHTTP(w, r)
	case strings.HasPrefix(host, "investors.") || host == "investors":
		m.investors.ServeHTTP(w, r)
	case strings.HasPrefix(host, "creditors.") || host == "creditors":
		m.creditors.ServeHTTP(w, r)
	case strings.HasPrefix(host, "debtors.") || host == "debtors":
		m.debtors.ServeHTTP(w, r)
	default:
		m.app.ServeHTTP(w, r)
	}
}

func resolveStaticDir(rel string) string {
	if _, err := os.Stat(rel); err == nil {
		return rel
	}
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		cand := filepath.Join(dir, "..", rel)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
		cand2 := filepath.Join(dir, rel)
		if _, err := os.Stat(cand2); err == nil {
			return cand2
		}
	}
	return rel
}

func main() {
	shared.LoadDotEnvIfPresent(".env")

	db := shared.InitDB()
	defer func() {
		if db != nil {
			_ = db.Close()
		}
	}()

	// Instantiate 7 Active Domain Handlers (IBC & BNS archived for later review)
	appHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/app"), "hayagriva-app", []string{})
	proHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/pro"), "hayagriva-pro", []string{})
	spacesHandler := home.NewRouter(db, resolveStaticDir("public/spaces"))
	practitionersHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/practitioners"), "practitioners", []string{"ip", "valuers", "forensics", "ca", "cs", "advocates", "cma", "cyber", "arbitrators", "practitioners", "professionals", "resoluters"})
	investorsHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/investors"), "investors", []string{"funds", "acquirers", "angels", "analysts", "investors"})
	creditorsHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/creditors"), "creditors", []string{"financial", "operational", "homebuyers", "workmen", "statutory", "creditors", "claimants"})
	debtorsHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/debtors"), "debtors", []string{"corporate", "msme", "guarantors", "debtors", "ppirp"})

	primaryDomain := strings.ToLower(strings.TrimSpace(os.Getenv("PRIMARY_DOMAIN")))

	masterRouter := &MultiHostRouter{
		app:           appHandler,
		pro:           proHandler,
		spaces:        spacesHandler,
		practitioners: practitionersHandler,
		investors:     investorsHandler,
		creditors:     creditorsHandler,
		debtors:       debtorsHandler,
		primaryDomain: primaryDomain,
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	isRender := os.Getenv("RENDER") != "" || os.Getenv("RENDER_SERVICE_ID") != ""

	// In local dev mode (not Render), spawn dedicated listeners for all 6 active portals
	if !isRender && os.Getenv("DISABLE_DEV_PORTS") != "true" {
		startDevListener := func(portStr, name string, handler http.Handler) {
			l, err := net.Listen("tcp", ":"+portStr)
			if err != nil {
				log.Printf("[DEV_PORT] Port %s in use or unavailable (%s), skipping dedicated listener\n", portStr, name)
				return
			}
			log.Printf("[DEV_PORT] %s listening locally on http://localhost:%s\n", name, portStr)
			go func() {
				if err := http.Serve(l, handler); err != nil && err != http.ErrServerClosed {
					log.Printf("[DEV_PORT] %s listener stopped: %v\n", name, err)
				}
			}()
		}

		startDevListener("3000", "Hayagriva Harness (hayagriva.app)", appHandler)
		startDevListener("3001", "Hayagriva Spaces LLP (hayagriva.space)", spacesHandler)
		startDevListener("3004", "Practitioners (practitioners.hayagriva.app)", practitionersHandler)
		startDevListener("3005", "Investors (investors.hayagriva.app)", investorsHandler)
		startDevListener("3006", "Creditors (creditors.hayagriva.app)", creditorsHandler)
		startDevListener("3007", "Debtors (debtors.hayagriva.app)", debtorsHandler)
		startDevListener("3008", "Hayagriva Professionals LLP (hayagriva.pro)", proHandler)
	}

	addr := ":" + port
	log.Printf("[INFO] ================================================================")
	log.Printf("[INFO] Hayagriva Two-LLP Multi-Domain Sovereign Engine")
	log.Printf("[INFO] ================================================================")
	log.Printf("[INFO] Unified Host Router listening on http://localhost%s (PRIMARY_DOMAIN=%q)\n", addr, primaryDomain)
	log.Printf("[INFO]   • Hayagriva App:     https://hayagriva.app (?domain=app)")
	log.Printf("[INFO]   • Hayagriva Pro:     https://hayagriva.pro (?domain=pro)")
	log.Printf("[INFO]   • Hayagriva Spaces:  https://hayagriva.space (?domain=space)")
	log.Printf("[INFO]   • Practitioners:     https://practitioners.hayagriva.app (?domain=practitioners)")
	log.Printf("[INFO]   • Investors:         https://investors.hayagriva.app (?domain=investors)")
	log.Printf("[INFO]   • Creditors:         https://creditors.hayagriva.app (?domain=creditors)")
	log.Printf("[INFO]   • Debtors:           https://debtors.hayagriva.app (?domain=debtors)")
	log.Printf("[INFO] ================================================================")

	if err := http.ListenAndServe(addr, masterRouter); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
