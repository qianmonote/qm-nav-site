package handler

import (
	"encoding/json"
	"net/http"

	"github.com/qianmonote/qm-nav-site/go-server/internal/db"
)

type Profile struct {
	AvatarURL string   `json:"avatarUrl"`
	Bio       string   `json:"bio"`
	Email     string   `json:"email"`
	GitHub    string   `json:"github"`
	Location  string   `json:"location"`
	Name      string   `json:"name"`
	Skills    []string `json:"skills"`
	Username  string   `json:"username"`
}

func GetAbout(w http.ResponseWriter, r *http.Request) {
	var p Profile
	err := db.Pool.QueryRow(
		r.Context(),
		`SELECT username, name, bio, location, skills, github, email, "avatarUrl" FROM profile LIMIT 1`,
	).Scan(&p.Username, &p.Name, &p.Bio, &p.Location, &p.Skills, &p.GitHub, &p.Email, &p.AvatarURL)
	if err != nil {
		http.Error(w, "profile not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}
