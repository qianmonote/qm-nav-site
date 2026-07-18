package handler

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/qianmonote/qm-nav-site/go-server/internal/cloudmap"
	lambdaclient "github.com/qianmonote/qm-nav-site/go-server/internal/lambda"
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

const (
	cloudmapNamespace = "internal.qm-nav.local"
	cloudmapService   = "lambda-about"
)

func GetAbout(w http.ResponseWriter, r *http.Request) {
	var p Profile
	var err error

	if os.Getenv("USE_LAMBDA") == "true" {
		p, err = getAboutFromLambda(r)
	} else {
		p, err = getAboutFromDB(r)
	}

	if err != nil {
		http.Error(w, "profile not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func getAboutFromDB(r *http.Request) (Profile, error) {
	var p Profile
	err := db.Pool.QueryRow(
		r.Context(),
		`SELECT username, name, bio, location, skills, github, email, "avatarUrl" FROM profile LIMIT 1`,
	).Scan(&p.Username, &p.Name, &p.Bio, &p.Location, &p.Skills, &p.GitHub, &p.Email, &p.AvatarURL)
	return p, err
}

func getAboutFromLambda(r *http.Request) (Profile, error) {
	arn, err := cloudmap.DiscoverLambdaARN(r.Context(), cloudmapNamespace, cloudmapService)
	if err != nil {
		return Profile{}, err
	}
	var p Profile
	err = lambdaclient.Invoke(r.Context(), arn, map[string]string{"path": "/api/about"}, &p)
	return p, err
}
