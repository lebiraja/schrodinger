// Package wine carries the patched Wine DLLs. They are LGPL-2.1-or-later, see README.md in this folder.
package wine

import _ "embed"

//go:embed dist/i386/taskschd.dll
var Taskschd32 []byte

//go:embed dist/x86_64/taskschd.dll
var Taskschd64 []byte
