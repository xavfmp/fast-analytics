// Package script embeds the tracking script served at /a.js.
package script

import _ "embed"

// JS is the pre-minified tracking script (must stay under 1024 bytes).
//
//go:embed a.js
var JS []byte
