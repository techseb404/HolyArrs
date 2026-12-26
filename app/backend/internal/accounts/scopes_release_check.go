package accounts

import "github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"

// A checked release's files: reading its .torrent manages the Library, as a pick does.
func init() {
	RoutePerms["GET /api/v1/releases/check/{id}/files/{rid}"] = webserver.PermManageLibrary
	// Which audio languages a movie has: counts only, for anyone who may ask for it.
	RoutePerms["POST /api/v1/releases/audio"] = webserver.PermAsk
	RoutePerms["GET /api/v1/releases/audio/{tmdb}"] = webserver.PermAsk
}
