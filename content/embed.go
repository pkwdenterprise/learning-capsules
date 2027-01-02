// Package courses holds every course's files, so they ship inside the program.
// Adding a course means adding a folder here with a course.json.
package courses

import "embed"

//go:embed *
var Files embed.FS
