package parts

// A checked release's files: on with movies, like the rest of Check releases.
func init() {
	routeOwners["GET /api/v1/releases/check/{id}/files/{rid}"] = movies
	routeOwners["POST /api/v1/releases/audio"] = movies
	routeOwners["GET /api/v1/releases/audio/{tmdb}"] = movies
}
