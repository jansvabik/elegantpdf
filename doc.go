// Package elegantpdf turns markdown into a typeset PDF.
//
// The layout is HTML and CSS printed by headless Chrome, so Chrome or Chromium
// must be installed. Styles and fonts are embedded.
//
// Documents are treated as untrusted: raw HTML is dropped, scripts and network
// access are blocked, images are read only from Options.Assets, and size, time
// and concurrency are bounded.
package elegantpdf
