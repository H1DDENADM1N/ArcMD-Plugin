// Command blind-watermark embeds, reads, replaces and removes an invisible
// zero-width text watermark in the current Markdown document.
//
// ArcMD does not apply Response.Edits yet, so mutating commands edit the whole
// file through space.write_file: they read disk bytes (not the normalized
// req.Document.Text), write with the SHA just read, and refuse dirty or
// concurrently changed files.
package main

import "arcmdplugin/sdk"

func main() { sdk.Main(handle) }

func handle(req sdk.Request) (sdk.Response, error) {
	return run(req, realDeps())
}
