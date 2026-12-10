package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/atulgrover/agenticprofessionals-net/internal/bns"
	"github.com/atulgrover/agenticprofessionals-net/internal/home"
	"github.com/atulgrover/agenticprofessionals-net/internal/ibc"
	"github.com/atulgrover/agenticprofessionals-net/internal/shared"
)

// MultiHostRouter directs incoming requests to the appropriate domain handler
// based on the HTTP Host header, PRIMARY_DOMAIN env var, or custom override headers/parameters.
type MultiHostRouter struct {
	home              http.Handler
	ibc               http.Handler
	bns               http.Handler
	professionalwatch http.Handler
	investorwatch     http.Handler
	creditorwatch     http.Handler
	debtorwatch       http.Handler
	primaryDomain     string
}

func (m *MultiHostRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. Direct portal path switchers
	switch r.URL.Path {
	case "/bns", "/bns/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "bns", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/ibc", "/ibc/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "ibc", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/professionalwatch", "/professionalwatch/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "professionalwatch", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/investorwatch", "/investorwatch/", "/inc", "/inc/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "investorwatch", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/creditorwatch", "/creditorwatch/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "creditorwatch", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/debtorwatch", "/debtorwatch/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "debtorwatch", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case "/home", "/home/":
		http.SetCookie(w, &http.Cookie{Name: "ap_portal", Value: "home", Path: "/", MaxAge: 86400 * 30, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}

	// 2. URL Query parameter override (?domain=investorwatch|creditorwatch|lexai|ibc|bns|home)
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
	isExplicitHost := strings.HasPrefix(host, "ibc.") || host == "ibc" ||
		strings.HasPrefix(host, "bns.") || host == "bns" ||
		strings.Contains(host, "professionalwatch") ||
		strings.Contains(host, "investorwatch") || strings.HasPrefix(host, "inc.") || host == "inc" ||
		strings.Contains(host, "creditorwatch") ||
		strings.Contains(host, "debtorwatch") ||
		strings.Contains(host, "hayagriva.app")

	if !isExplicitHost {
		if c, err := r.Cookie("ap_portal"); err == nil && c.Value != "" {
			host = strings.ToLower(c.Value)
		} else if m.primaryDomain != "" {
			host = m.primaryDomain
		}
	}

	// 5. Domain Dispatch:
	switch {
	case strings.Contains(host, "professionalwatch"):
		m.professionalwatch.ServeHTTP(w, r)
	case strings.Contains(host, "investorwatch") || strings.HasPrefix(host, "inc.") || host == "inc":
		m.investorwatch.ServeHTTP(w, r)
	case strings.Contains(host, "creditorwatch"):
		m.creditorwatch.ServeHTTP(w, r)
	case strings.Contains(host, "debtorwatch"):
		m.debtorwatch.ServeHTTP(w, r)
	case strings.HasPrefix(host, "ibc.") || host == "ibc":
		m.ibc.ServeHTTP(w, r)
	case strings.HasPrefix(host, "bns.") || host == "bns":
		m.bns.ServeHTTP(w, r)
	default:
		m.home.ServeHTTP(w, r)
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

	// Instantiate Domain Handlers
	homeHandler := home.NewRouter(db, resolveStaticDir("public/home"))
	ibcHandler := ibc.NewRouter(db, resolveStaticDir("public/ibc"))
	bnsHandler := bns.NewRouter(db, resolveStaticDir("public/bns"))
	professionalHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/professionalwatch"), "professionalwatch", []string{"ip", "valuers", "forensics", "ca", "cs", "advocates", "cma", "cyber", "arbitrators", "professionals", "resoluters"})
	investorHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/investorwatch"), "investorwatch", []string{"funds", "acquirers", "angels", "analysts", "investors"})
	creditorHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/creditorwatch"), "creditorwatch", []string{"financial", "operational", "homebuyers", "workmen", "statutory", "creditors", "claimants"})
	debtorHandler := ibc.NewDomainRouter(db, resolveStaticDir("public/debtorwatch"), "debtorwatch", []string{"corporate", "msme", "guarantors", "debtors", "ppirp"})

	primaryDomain := strings.ToLower(strings.TrimSpace(os.Getenv("PRIMARY_DOMAIN")))

	masterRouter := &MultiHostRouter{
		home:              homeHandler,
		ibc:               ibcHandler,
		bns:               bnsHandler,
		professionalwatch: professionalHandler,
		investorwatch:     investorHandler,
		creditorwatch:     creditorHandler,
		debtorwatch:       debtorHandler,
		primaryDomain:     primaryDomain,
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	isRender := os.Getenv("RENDER") != "" || os.Getenv("RENDER_SERVICE_ID") != ""

	// In local dev mode (not Render), spawn dedicated backward-compatible listeners
	// on ports 3000, 3002, 3003 in background goroutines if ports are available.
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

		startDevListener("3000", "Hayagriva LLP (hayagriva.app)", homeHandler)
		startDevListener("3002", "IBC Practice Hub (ibc)", ibcHandler)
		startDevListener("3003", "BNS Criminal Law Hub (bns)", bnsHandler)
		startDevListener("3004", "ProfessionalWatch (professionalwatch.in)", professionalHandler)
		startDevListener("3005", "InvestorWatch (investorwatch.in)", investorHandler)
		startDevListener("3006", "CreditorWatch (creditorwatch.in)", creditorHandler)
		startDevListener("3007", "DebtorWatch (debtorwatch.in)", debtorHandler)
	}

	addr := ":" + port
	log.Printf("[INFO] ================================================================")
	log.Printf("[INFO] Agentic Professionals Multi-Domain Sovereign Engine")
	log.Printf("[INFO] ================================================================")
	log.Printf("[INFO] Unified Host Router listening on http://localhost%s (PRIMARY_DOMAIN=%q)\n", addr, primaryDomain)
	log.Printf("[INFO]   • Hayagriva LLP:     https://hayagriva.app (?domain=home)\n")
	log.Printf("[INFO]   • ProfessionalWatch: https://professionalwatch.in (?domain=professionalwatch)\n")
	log.Printf("[INFO]   • InvestorWatch:     https://investorwatch.in (?domain=investorwatch)\n")
	log.Printf("[INFO]   • CreditorWatch:     https://creditorwatch.in (?domain=creditorwatch)\n")
	log.Printf("[INFO]   • DebtorWatch:       https://debtorwatch.in (?domain=debtorwatch)\n")
	log.Printf("[INFO] ================================================================")

	if err := http.ListenAndServe(addr, masterRouter); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
