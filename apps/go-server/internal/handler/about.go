package handler

import (
	"encoding/json"
	"net/http"
)

type Profile struct {
	Username    string   `json:"username"`
	Name        string   `json:"name"`
	Bio         string   `json:"bio"`
	Location    string   `json:"location"`
	Skills      []string `json:"skills"`
	GitHub      string   `json:"github"`
	Email       string   `json:"email"`
	AvatarURL   string   `json:"avatarUrl"`
}

func GetAbout(w http.ResponseWriter, r *http.Request) {
	profile := Profile{
		Username:  "qianmonote",
		Name:      "Qian Mo",
		Bio:       "Full-stack developer building modern web applications with Go, TypeScript, and cloud-native infrastructure. Passionate about clean architecture, developer experience, and shipping fast.",
		Location:  "Remote",
		Skills:    []string{"Go", "TypeScript", "React", "PostgreSQL", "AWS", "Docker", "Kubernetes"},
		GitHub:    "https://github.com/qianmonote",
		Email:     "qianmonote@gmail.com",
		AvatarURL: "https://avatars.githubusercontent.com/u/qianmonote",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}
