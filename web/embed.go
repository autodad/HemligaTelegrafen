// Package webassets bäddar in alla templates och statiska filer i binären.
// Servern behöver därför inga externa filer vid drift och kan inte serving
// på något annat.
package webassets

import "embed"

//go:embed templates static
var FS embed.FS
