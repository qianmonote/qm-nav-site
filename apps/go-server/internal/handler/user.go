package handler

import (
	"encoding/json"
	"net/http"

	"github.com/qianmonote/qm-nav-site/go-server/internal/db"
	"github.com/qianmonote/qm-nav-site/go-server/internal/model"
)

func ListUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Pool.Query(
		r.Context(),
		`SELECT id, name, email, "emailVerified", image, "createdAt", "updatedAt" FROM "user" ORDER BY "createdAt" DESC`,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.EmailVerified, &u.Image, &u.CreatedAt, &u.UpdatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
