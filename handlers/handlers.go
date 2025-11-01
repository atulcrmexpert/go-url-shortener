package handlers

import (
    "context"
    "database/sql"
    "encoding/json"
    "errors"
    "io"
    "math/rand"
    "net/http"
    "regexp"
    "strings"
    "time"

    _ "github.com/lib/pq"
)

type Handler struct {
    DB *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
    return &Handler{DB: db}
}

type shortenRequest struct {
    URL    string `json:"url"`
    Custom string `json:"custom,omitempty"`
    // ExpireDays int    `json:"expire_days,omitempty"`
}

type shortenResponse struct {
    Code string `json:"code"`
    URL  string `json:"url"`
}

var urlRegex = regexp.MustCompile(`^(https?://)`)

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
    var req shortenRequest
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "invalid body", http.StatusBadRequest)
        return
    }
    if err := json.Unmarshal(body, &req); err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }

    req.URL = strings.TrimSpace(req.URL)
    if req.URL == "" {
        http.Error(w, "url is required", http.StatusBadRequest)
        return
    }
    if !urlRegex.MatchString(req.URL) {
        // assume http if scheme missing
        req.URL = "https://" + req.URL
    }

    ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
    defer cancel()

    code := req.Custom
    if code != "" {
        // validate custom
        if !isValidCode(code) {
            http.Error(w, "invalid custom code (only [A-Za-z0-9-_] allowed, 3-64 chars)", http.StatusBadRequest)
            return
        }
        // try insert
        if err := insertURL(ctx, h.DB, code, req.URL, time.Time{}); err != nil {
            if errors.Is(err, ErrDuplicate) {
                http.Error(w, "custom code already taken", http.StatusConflict)
                return
            }
            http.Error(w, "internal error", http.StatusInternalServerError)
            return
        }
    } else {
        // generate unique code
        for i := 0; i < 5; i++ {
            c := randString(6)
            if err := insertURL(ctx, h.DB, c, req.URL, time.Time{}); err != nil {
                if errors.Is(err, ErrDuplicate) {
                    continue
                }
                http.Error(w, "internal error", http.StatusInternalServerError)
                return
            }
            code = c
            break
        }
        if code == "" {
            http.Error(w, "failed to generate code, try again", http.StatusInternalServerError)
            return
        }
    }

    resp := shortenResponse{Code: code, URL: req.URL}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
    vars := muxVars(r)
    code := vars["code"]
    if code == "" {
        http.Error(w, "code required", http.StatusBadRequest)
        return
    }

    ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
    defer cancel()

    original, expireAt, err := getOriginal(ctx, h.DB, code)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            http.NotFound(w, r)
            return
        }
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    if !expireAt.IsZero() && time.Now().After(expireAt) {
        http.NotFound(w, r)
        return
    }

    // increment visits (best-effort async via background goroutine)
    go func() {
        _ = incrementVisits(context.Background(), h.DB, code)
    }()

    http.Redirect(w, r, original, http.StatusFound)
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
    vars := muxVars(r)
    code := vars["code"]
    if code == "" {
        http.Error(w, "code required", http.StatusBadRequest)
        return
    }
    ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
    defer cancel()

    original, expireAt, err := getOriginal(ctx, h.DB, code)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            http.NotFound(w, r)
            return
        }
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }

    var visits int64
    err = h.DB.QueryRowContext(ctx, "SELECT visits FROM urls WHERE code = $1", code).Scan(&visits)
    if err != nil {
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }

    out := map[string]interface{}{
        "code":      code,
        "original":  original,
        "visits":    visits,
        "expiresAt": expireAt,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(out)
}

// helpers and DB-level ops

var ErrDuplicate = errors.New("duplicate code")

func insertURL(ctx context.Context, db *sql.DB, code, original string, expireAt time.Time) error {
    var exp interface{}
    if expireAt.IsZero() {
        exp = nil
    } else {
        exp = expireAt
    }
    _, err := db.ExecContext(ctx, "INSERT INTO urls (code, original, expire_at) VALUES ($1, $2, $3)", code, original, exp)
    if err != nil {
        // unique violation check (Postgres)
        if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate key") {
            return ErrDuplicate
        }
        return err
    }
    return nil
}

func getOriginal(ctx context.Context, db *sql.DB, code string) (string, time.Time, error) {
    var original string
    var expireAt sql.NullTime
    err := db.QueryRowContext(ctx, "SELECT original, expire_at FROM urls WHERE code = $1", code).Scan(&original, &expireAt)
    if err != nil {
        return "", time.Time{}, err
    }
    if expireAt.Valid {
        return original, expireAt.Time, nil
    }
    return original, time.Time{}, nil
}

func incrementVisits(ctx context.Context, db *sql.DB, code string) error {
    _, err := db.ExecContext(ctx, "UPDATE urls SET visits = visits + 1 WHERE code = $1", code)
    return err
}

func isValidCode(s string) bool {
    if len(s) < 3 || len(s) > 64 {
        return false
    }
    for _, r := range s {
        if !(('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') || ('0' <= r && r <= '9') || r == '-' || r == '_') {
            return false
        }
    }
    return true
}

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func randString(n int) string {
    rand.Seed(time.Now().UnixNano())
    b := make([]rune, n)
    for i := range b {
        b[i] = letters[rand.Intn(len(letters))]
    }
    return string(b)
}

// tiny muxVars helper to avoid importing mux in this file's top-level imports
func muxVars(r *http.Request) map[string]string {
    // Attempt to get vars using gorilla/mux if available in context
    if v := r.Context().Value("muxVars"); v != nil {
        if m, ok := v.(map[string]string); ok {
            return m
        }
    }
    // fallback: parse from URL path segments (used only for our simple patterns)
    parts := strings.Split(r.URL.Path, "/")
    result := map[string]string{}
    // patterns: /s/{code} or /stats/{code}
    if len(parts) >= 3 {
        result["code"] = parts[2]
    }
    return result
}
