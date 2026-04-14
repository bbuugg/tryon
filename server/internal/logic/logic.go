// Package logic is the root import for all logic sub-packages.
// Importing this package triggers all init() registrations inside child packages.
package logic

import (
	_ "server/internal/logic/aitask/adapter"
	_ "server/internal/logic/image"
	_ "server/internal/logic/tryon"
	_ "server/internal/logic/video"
	_ "server/internal/logic/workflow"
)
