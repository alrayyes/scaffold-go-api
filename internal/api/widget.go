package api

import "net/http"

// Widget is the example resource this scaffold ships. Matches
// components.schemas.Widget in api/openapi.yaml.
type Widget struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func handleGetWidget(widgets map[string]Widget) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		widget, ok := widgets[r.PathValue("id")]
		if !ok {
			return newProblem(http.StatusNotFound, "unknown widget")
		}
		writeJSON(w, http.StatusOK, widget)
		return nil
	}
}
