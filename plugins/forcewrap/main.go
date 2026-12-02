// Command force-wrap reflows overlong Markdown lines at word boundaries.
//
// ArcMD does not apply Response.Edits yet, so the command edits the whole file
// through space.write_file: it reads the disk bytes (not the normalized
// req.Document.Text), writes with the SHA it just read, and refuses dirty or
// concurrently changed files.
package main

import "arcmdplugin/sdk"

func main() { sdk.Main(handle) }

func handle(req sdk.Request) (sdk.Response, error) {
	return run(req, realDeps())
}
