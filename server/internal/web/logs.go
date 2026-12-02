package web

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxLogLines     = 5000
	maxLogBytes     = 4 << 20
	maxLogLineBytes = 16 << 10
	maxLogOutput    = 1000
)

var (
	logServerTime = regexp.MustCompile(`time="?([0-9T:\.\-\+Z]+)"?\s+level=([A-Za-z]+)`)
	logMediaTime  = regexp.MustCompile(`^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2})\s+(INF|WRN|ERR|DBG)\s+(.*)$`)
	logSecretKV   = regexp.MustCompile(`(?i)((?:password|passwd|pass|token|secret|api[_-]?key|authorization|cookie|csrf|livedock_session|livedock_csrf|camdeck_session|camdeck_csrf|hlsSession|cookieCheck)[=:]\s*)("[^"]*"|'[^']*'|[^\s,;]+)`)
	logURLUser    = regexp.MustCompile(`(?i)(rtsps?|https?)://[^/\s@?#]+@`)
	logURLQuery   = regexp.MustCompile(`(?i)((?:rtsps?|https?)://[^\s"\x27<>?]+)[?][^\s"\x27<>]*`)
	logBearer     = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=-]+`)
)

type logEntry struct {
	Time     time.Time
	TimeText string
	Service  string
	Severity string
	Message  string
}

type logFilter struct {
	Service  string
	Severity string
	Period   string
	Query    string
	Limit    int
	Auto     bool
}

type logsData struct {
	Entries     []logEntry
	Filter      logFilter
	ServerError string
	MediaError  string
	Periods     []logPeriod
	Limits      []int
}

type logPeriod struct {
	Value string
	Label string
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	filter := logFilter{
		Service:  r.URL.Query().Get("service"),
		Severity: r.URL.Query().Get("severity"),
		Period:   r.URL.Query().Get("period"),
		Query:    strings.TrimSpace(r.URL.Query().Get("q")),
		Limit:    200,
		Auto:     r.URL.Query().Get("auto") == "1",
	}
	switch filter.Service {
	case "server", "mediamtx", "all":
	default:
		filter.Service = "all"
	}
	switch filter.Severity {
	case "debug", "info", "warn", "error", "all":
	default:
		filter.Severity = "all"
	}
	switch filter.Period {
	case "15m", "1h", "24h", "7d", "all":
	default:
		filter.Period = "all"
	}
	if value, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && value >= 50 && value <= maxLogOutput {
		filter.Limit = value
	}
	if len(filter.Query) > 120 {
		filter.Query = filter.Query[:120]
	}

	data := logsData{
		Filter: filter,
		Periods: []logPeriod{
			{Value: "15m", Label: "15 minutos"},
			{Value: "1h", Label: "1 hora"},
			{Value: "24h", Label: "24 horas"},
			{Value: "7d", Label: "7 dias"},
			{Value: "all", Label: "Tudo"},
		},
		Limits: []int{100, 200, 500, 1000},
	}
	if filter.Service == "all" || filter.Service == "server" {
		lines, err := readLogTail(s.cfg.LogFile, maxLogBytes, maxLogLines)
		if err != nil {
			data.ServerError = logReadError("LiveDock Server", err)
		} else {
			data.Entries = append(data.Entries, parseServerLog(lines)...)
		}
	}
	if filter.Service == "all" || filter.Service == "mediamtx" {
		lines, err := readLogTail(s.cfg.MediaMTXLogFile, maxLogBytes, maxLogLines)
		if err != nil {
			data.MediaError = logReadError("MediaMTX", err)
		} else {
			data.Entries = append(data.Entries, parseMediaMTXLog(lines)...)
		}
	}
	now := s.now()
	data.Entries = filterLogEntries(data.Entries, filter, now)
	sort.SliceStable(data.Entries, func(i, j int) bool {
		left, right := data.Entries[i].Time, data.Entries[j].Time
		if left.IsZero() || right.IsZero() {
			return false
		}
		return left.After(right)
	})
	if len(data.Entries) > filter.Limit {
		data.Entries = data.Entries[:filter.Limit]
	}
	page := pageData{Title: "Logs", User: user, CSRF: session.CSRFToken, Data: data, BodyClass: "logs-page"}
	s.render(w, "logs", page)
}

func logReadError(name string, err error) string {
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Sprintf("Arquivo de log do %s ainda não existe.", name)
	}
	if errors.Is(err, os.ErrPermission) {
		return fmt.Sprintf("Sem permissão de leitura para o log do %s.", name)
	}
	return fmt.Sprintf("Não foi possível ler o log do %s.", name)
}

func readLogTail(path string, maxBytes int64, maxLines int) ([]string, error) {
	if strings.TrimSpace(path) == "" {
		return nil, os.ErrNotExist
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("log source is not a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	start := int64(0)
	if info.Size() > maxBytes {
		start = info.Size() - maxBytes
		if _, err := file.Seek(start, io.SeekStart); err != nil {
			return nil, err
		}
	}
	scanner := bufio.NewScanner(io.LimitReader(file, info.Size()-start))
	scanner.Buffer(make([]byte, 0, 16*1024), maxLogLineBytes)
	var lines []string
	for scanner.Scan() {
		if start > 0 && len(lines) == 0 {
			// The first line after a seek may be partial.
			start = 0
			continue
		}
		lines = append(lines, scanner.Text())
		if len(lines) > maxLines*2 {
			lines = lines[len(lines)-maxLines:]
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return lines, nil
}

func parseServerLog(lines []string) []logEntry {
	out := make([]logEntry, 0, len(lines))
	for _, line := range lines {
		entry := logEntry{Service: "server", Severity: "INFO", Message: line}
		if match := logServerTime.FindStringSubmatch(line); len(match) == 3 {
			if parsed, err := time.Parse(time.RFC3339Nano, match[1]); err == nil {
				entry.Time = parsed
				entry.TimeText = parsed.Format("02/01 15:04:05")
			}
			entry.Severity = normalizeSeverity(match[2])
		}
		entry.Message = sanitizeLogLine(line)
		out = append(out, entry)
	}
	return out
}

func parseMediaMTXLog(lines []string) []logEntry {
	out := make([]logEntry, 0, len(lines))
	for _, line := range lines {
		entry := logEntry{Service: "mediamtx", Severity: "INFO", Message: line}
		if match := logMediaTime.FindStringSubmatch(line); len(match) == 4 {
			if parsed, err := time.ParseInLocation("2006/01/02 15:04:05", match[1], time.Local); err == nil {
				entry.Time = parsed
				entry.TimeText = parsed.Format("02/01 15:04:05")
			}
			entry.Severity = normalizeSeverity(match[2])
		}
		entry.Message = sanitizeLogLine(line)
		out = append(out, entry)
	}
	return out
}

func normalizeSeverity(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "DEBUG", "DBG":
		return "DEBUG"
	case "WARN", "WARNING", "WRN":
		return "WARN"
	case "ERROR", "ERR", "FATAL", "PANIC":
		return "ERROR"
	default:
		return "INFO"
	}
}

func filterLogEntries(entries []logEntry, filter logFilter, now time.Time) []logEntry {
	var cutoff time.Time
	switch filter.Period {
	case "15m":
		cutoff = now.Add(-15 * time.Minute)
	case "1h":
		cutoff = now.Add(-time.Hour)
	case "24h":
		cutoff = now.Add(-24 * time.Hour)
	case "7d":
		cutoff = now.Add(-7 * 24 * time.Hour)
	}
	query := strings.ToLower(filter.Query)
	out := make([]logEntry, 0, len(entries))
	for _, entry := range entries {
		if filter.Service != "all" && entry.Service != filter.Service {
			continue
		}
		if filter.Severity != "all" && strings.ToLower(entry.Severity) != filter.Severity {
			continue
		}
		if !cutoff.IsZero() {
			if entry.Time.IsZero() || entry.Time.Before(cutoff) {
				continue
			}
		}
		if query != "" && !strings.Contains(strings.ToLower(entry.Message), query) {
			continue
		}
		out = append(out, entry)
	}
	return out
}

func sanitizeLogLine(line string) string {
	line = logURLUser.ReplaceAllString(line, "$1://[redacted]@")
	line = logURLQuery.ReplaceAllString(line, "$1?[redacted]")
	line = logSecretKV.ReplaceAllString(line, "$1[redacted]")
	line = logBearer.ReplaceAllString(line, "$1[redacted]")
	if len(line) > 2000 {
		line = line[:2000]
		for !utf8.ValidString(line) && len(line) > 0 {
			line = line[:len(line)-1]
		}
		line += "…"
	}
	return line
}
