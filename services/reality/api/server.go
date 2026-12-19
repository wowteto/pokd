// Package api is the REST transport for the Reality ecosystem. It is thin by
// design: authentication, rate limiting, idempotency, JSON decoding and
// status-code mapping only. All use cases live in app.Service, all ecosystem
// capabilities sit behind ports interfaces — swapping any adapter (store,
// chain, payment, bus) never touches this package.
package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/pokd/pokd/services/reality/app"
	"github.com/pokd/pokd/services/reality/domain"
	"github.com/pokd/pokd/services/reality/ports"
)

// Config configures the HTTP transport.
type Config struct {
	Token string // optional shared API token (X-POKD-Token), gateway pattern
}

// Server is the REST transport over app.Service.
type Server struct {
	App    *app.Service
	Config Config

	rateMu sync.Mutex
	rate   map[string]*rateWindow
}

type rateWindow struct {
	start time.Time
	count int
}

func NewServer(appSvc *app.Service) *Server {
	return &Server{App: appSvc, rate: map[string]*rateWindow{}}
}

// Handler returns the routed HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /", s.handleMarketplacePage)
	mux.HandleFunc("GET /api/v1/marketplace", s.handleMarketplaceJSON)
	mux.HandleFunc("GET /api/v1/chain/status", s.handleChainStatus)
	mux.HandleFunc("GET /api/v1/events", s.handleEvents)
	mux.HandleFunc("GET /api/v1/audit", s.handleAudit)

	mux.HandleFunc("POST /api/v1/objects", s.mutate(s.createObject))
	mux.HandleFunc("GET /api/v1/objects", s.listObjects)
	mux.HandleFunc("GET /api/v1/objects/{id}", s.getObject)
	mux.HandleFunc("POST /api/v1/objects/{id}/versions", s.mutate(s.createObjectVersion))
	mux.HandleFunc("POST /api/v1/objects/{id}/publish", s.mutate(s.publishObject))
	mux.HandleFunc("POST /api/v1/objects/{id}/anchor", s.mutate(s.anchorObject))
	mux.HandleFunc("GET /api/v1/objects/{id}/offers", s.listObjectOffers)

	mux.HandleFunc("POST /api/v1/offers", s.mutate(s.createOffer))
	mux.HandleFunc("GET /api/v1/offers", s.listOffers)
	mux.HandleFunc("GET /api/v1/offers/{id}", s.getOffer)
	mux.HandleFunc("POST /api/v1/offers/{id}/withdraw", s.mutate(s.withdrawOffer))
	mux.HandleFunc("POST /api/v1/offers/{id}/quote", s.mutate(s.createQuote))
	mux.HandleFunc("GET /api/v1/quotes/{id}", s.getQuote)

	mux.HandleFunc("POST /api/v1/demands", s.mutate(s.createDemand))
	mux.HandleFunc("GET /api/v1/demands", s.listDemands)
	mux.HandleFunc("GET /api/v1/demands/{id}", s.getDemand)
	mux.HandleFunc("POST /api/v1/demands/{id}/match", s.mutate(s.matchDemand))
	mux.HandleFunc("GET /api/v1/demands/{id}/matches", s.listDemandMatches)

	mux.HandleFunc("POST /api/v1/rights", s.mutate(s.createRight))
	mux.HandleFunc("GET /api/v1/rights", s.listRights)
	mux.HandleFunc("GET /api/v1/rights/{id}", s.getRight)
	mux.HandleFunc("POST /api/v1/rights/{id}/assign", s.mutate(s.assignRight))
	mux.HandleFunc("POST /api/v1/rights/{id}/authorize", s.mutate(s.authorizeRight))
	mux.HandleFunc("POST /api/v1/rights/{id}/revoke", s.mutate(s.revokeRight))
	mux.HandleFunc("POST /api/v1/rights/{id}/exercise", s.mutate(s.exerciseRight))
	mux.HandleFunc("POST /api/v1/rights/{id}/settle", s.mutate(s.settleRight))

	mux.HandleFunc("POST /api/v1/agents", s.mutate(s.createAgent))
	mux.HandleFunc("GET /api/v1/agents", s.listAgents)
	mux.HandleFunc("GET /api/v1/agents/{id}", s.getAgent)
	mux.HandleFunc("GET /api/v1/agents/{id}/policy", s.getAgentPolicy)
	mux.HandleFunc("POST /api/v1/agents/{id}/authorize", s.mutate(s.updateAgentPolicy))
	mux.HandleFunc("POST /api/v1/agents/{id}/revoke", s.mutate(s.revokeAgent))

	mux.HandleFunc("POST /api/v1/orders", s.mutate(s.createOrder))
	mux.HandleFunc("GET /api/v1/orders", s.listOrders)
	mux.HandleFunc("GET /api/v1/orders/{id}", s.getOrder)
	mux.HandleFunc("GET /api/v1/orders/{id}/receipt", s.getReceipt)
	mux.HandleFunc("POST /webhooks/{providerID}", s.handleWebhook)

	mux.HandleFunc("POST /api/v1/fulfillments", s.mutate(s.createFulfillment))
	mux.HandleFunc("GET /api/v1/fulfillments/{id}", s.getFulfillment)
	mux.HandleFunc("POST /api/v1/fulfillments/{id}/ack", s.mutate(s.ackFulfillment))

	mux.HandleFunc("POST /api/v1/proofs", s.mutate(s.createProof))
	mux.HandleFunc("GET /api/v1/proofs/{id}", s.getProof)
	mux.HandleFunc("GET /api/v1/proofs", s.listProofs)

	mux.HandleFunc("POST /api/v1/disputes", s.mutate(s.createDispute))
	mux.HandleFunc("GET /api/v1/disputes/{id}", s.getDispute)
	mux.HandleFunc("POST /api/v1/disputes/{id}/resolve", s.mutate(s.resolveDispute))

	mux.HandleFunc("POST /api/v1/bounties", s.mutate(s.createBounty))
	mux.HandleFunc("GET /api/v1/bounties", s.listBounties)
	mux.HandleFunc("GET /api/v1/bounties/{id}", s.getBounty)
	mux.HandleFunc("POST /api/v1/bounties/{id}/claim", s.mutate(s.claimBounty))
	mux.HandleFunc("POST /api/v1/bounties/{id}/submit", s.mutate(s.submitBounty))
	mux.HandleFunc("POST /api/v1/bounties/{id}/accept", s.mutate(s.acceptBounty))
	mux.HandleFunc("POST /api/v1/bounties/{id}/reject", s.mutate(s.rejectBounty))

	return s.withAuthRateLimit(mux)
}

func (s *Server) withAuthRateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.rateAllow(r) {
			writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}
		if s.Config.Token != "" && strings.HasPrefix(r.URL.Path, "/api/v1/") {
			if r.Header.Get("X-POKD-Token") != s.Config.Token {
				writeError(w, http.StatusUnauthorized, "missing or invalid API token")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) rateAllow(r *http.Request) bool {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	if s.rate == nil {
		s.rate = map[string]*rateWindow{}
	}
	now := time.Now().UTC()
	win, ok := s.rate[r.RemoteAddr]
	if !ok || now.Sub(win.start) > time.Minute {
		s.rate[r.RemoteAddr] = &rateWindow{start: now, count: 1}
		return true
	}
	win.count++
	return win.count <= 600
}

type captureWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (c *captureWriter) WriteHeader(status int) {
	c.status = status
	c.ResponseWriter.WriteHeader(status)
}

func (c *captureWriter) Write(b []byte) (int, error) {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	c.body.Write(b)
	return c.ResponseWriter.Write(b)
}

// mutate wraps POSTs with body limits, forbidden-key rejection (privacy by
// schema) and Idempotency-Key handling via the store port.
func (s *Server) mutate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeError(w, http.StatusBadRequest, "read body: "+err.Error())
			return
		}
		var generic any
		if len(bytes.TrimSpace(body)) > 0 {
			if err := json.Unmarshal(body, &generic); err != nil {
				writeError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			if key, bad := domain.ContainsForbiddenKey(generic); bad {
				writeError(w, http.StatusBadRequest, fmt.Sprintf("forbidden field %q: personal data and secrets are never accepted", key))
				return
			}
		}
		hash := sha256.Sum256(body)
		reqHash := hex.EncodeToString(hash[:])
		idemKey := r.Header.Get("Idempotency-Key")
		if idemKey != "" {
			if rec, ok, _ := s.App.Store.IdempotencyGet(idemKey); ok {
				if rec.RequestHash != reqHash {
					writeError(w, http.StatusConflict, domain.ErrIdempotencyDiff.Error())
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Content-Type-Options", "nosniff")
				w.WriteHeader(rec.Status)
				_, _ = w.Write([]byte(rec.Body)) // #nosec G705 -- stored JSON response from prior mutate() call with nosniff+application/json
				return
			}
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
		cw := &captureWriter{ResponseWriter: w}
		next(cw, r)
		if idemKey != "" {
			status := cw.status
			if status == 0 {
				status = http.StatusOK
			}
			_ = s.App.Store.IdempotencyPut(&domain.IdemRecord{Key: idemKey, RequestHash: reqHash, Status: status, Body: cw.body.String()})
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]any{"code": status, "message": msg}})
}

func fail(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, domain.ErrDuplicate) || errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrIdempotencyDiff):
		status = http.StatusConflict
	}
	writeError(w, status, err.Error())
}

func actorID(r *http.Request) string { return r.Header.Get("X-POKD-DID") }

func decodeJSON(r *http.Request, out any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	return json.Unmarshal(body, out)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "pokd-reality", "profile_d": true, "architecture": "decoupled: domain/ports/app/adapters/api"})
}

func (s *Server) handleChainStatus(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{
		"profile":   "D",
		"note":      "POKD has no EVM (Phase Zero). EVM adapter methods return ErrEVMNotSupported.",
		"finality":  domain.FinalityOffChain,
		"connected": false,
	}
	if s.App.Chain != nil {
		chainID, err := s.App.Chain.ChainID(r.Context())
		if err == nil {
			out["connected"] = true
			out["chain_id"] = chainID
			if h, hash, err := s.App.Chain.LatestBlock(r.Context()); err == nil {
				out["height"] = h
				out["latest_block_hash"] = hash
			}
			if fin, err := s.App.Chain.FinalityStatus(r.Context()); err == nil {
				out["finality_status"] = fin
			}
		} else {
			out["error"] = err.Error()
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	lister, ok := s.App.Bus.(ports.EventLister)
	if !ok || lister == nil {
		writeJSON(w, http.StatusOK, map[string]any{"events": []domain.Event{}, "count": 0, "note": "event bus does not expose listing"})
		return
	}
	evts := lister.List()
	writeJSON(w, http.StatusOK, map[string]any{"events": evts, "count": len(evts)})
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	evs, err := s.App.AuditList(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit_events": evs})
}

func (s *Server) handleMarketplaceJSON(w http.ResponseWriter, r *http.Request) {
	objects, _ := s.App.ListObjects(r.Context(), app.ObjectFilter{})
	offers, _ := s.App.ListOffers(r.Context(), "", "")
	orders, _ := s.App.ListOrders(r.Context(), app.OrderFilter{})
	active := 0
	for _, o := range offers {
		if o.Status == "ACTIVE" {
			active++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"objects":       len(objects),
		"active_offers": active,
		"orders":        len(orders),
		"note":          "Asking prices are seller-set; they are not market value. Counts only — no fabricated statistics.",
		"profile":       "D",
		"finality_note": "Records are off-chain / non-final unless they carry anchor references.",
	})
}

func (s *Server) handleMarketplacePage(w http.ResponseWriter, r *http.Request) {
	objects, _ := s.App.ListObjects(r.Context(), app.ObjectFilter{})
	offers, _ := s.App.ListOffers(r.Context(), "ACTIVE", "")
	byID := map[string]*domain.RealityObject{}
	for _, o := range objects {
		byID[o.ID] = o
	}
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html lang=\"en\"><head><meta charset=\"utf-8\">")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">")
	b.WriteString("<title>POKD Reality Marketplace (MVP)</title><style>body{font-family:system-ui;margin:24px;background:#0b0e14;color:#e6edf3}table{border-collapse:collapse}td,th{border:1px solid #263046;padding:6px 10px}.mut{color:#9fb0c3}</style></head><body>")
	b.WriteString("<h1>POKD Reality Marketplace — MVP</h1>")
	b.WriteString("<p class=\"mut\">Asking prices are seller-set and are not market value. Records without anchor references are off-chain / non-final. POKD has no EVM (Profile D); payments are evidence-bound, never custodied here.</p>")
	b.WriteString("<table><tr><th>Object</th><th>Category</th><th>Seller</th><th>Asking price</th><th>Billing unit</th><th>Rights</th><th>Status</th></tr>")
	for _, o := range offers {
		obj := byID[o.ObjectID]
		title, cat := o.ObjectID, ""
		if obj != nil {
			title, cat = obj.Title, obj.Category
			if obj.Synthetic {
				title += " (synthetic)"
			}
		}
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td><td>%d %s</td><td>%s</td><td>%s</td><td>%s</td></tr>",
			html.EscapeString(title), html.EscapeString(cat), html.EscapeString(o.SellerID),
			o.PriceMinor, html.EscapeString(o.Currency), html.EscapeString(o.BillingUnit),
			html.EscapeString(strings.Join(o.RightsGranted, ", ")), html.EscapeString(o.Status))
	}
	b.WriteString("</table></body></html>")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}
