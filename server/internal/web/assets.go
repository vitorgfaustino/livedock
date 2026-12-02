package web

import "embed"

// Assets contains the embedded web interface and local media libraries. HTMX
// is pinned at 2.0.4 (Zero-Clause BSD) and HLS.js at 1.7.4 (Apache-2.0); their
// license texts are embedded under static/.
//
//go:embed templates/*.html static
var Assets embed.FS
