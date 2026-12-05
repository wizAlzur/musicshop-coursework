package rest

import (
	"net/http"
	"time"

	"musicshop/gateway/adapters/rest/internal/respond"
	"musicshop/gateway/adapters/rest/middleware"
	"musicshop/gateway/core"
)

func userDTO(u core.User) any {
	return map[string]any{"id": u.ID, "email": u.Email, "name": u.Name, "role": u.Role}
}
func (s *Server) register(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if err := decode(w, r, &input); err != nil {
		return err
	}
	u, err := s.identity.Register(r.Context(), input.Email, input.Password, input.Name)
	if err != nil {
		return err
	}
	respond.JSON(w, 201, userDTO(u))
	return nil
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &input); err != nil {
		return err
	}
	v, err := s.identity.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		return err
	}
	respond.JSON(w, 200, map[string]any{"user": userDTO(v.User), "access_token": v.Token, "token_type": "Bearer", "expires_at": v.ExpiresAt.UTC().Format(time.RFC3339)})
	return nil
}
func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	respond.JSON(w, 200, userDTO(core.Actor(r.Context())))
	return nil
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.identity.Logout(r.Context(), middleware.Bearer(r)); err != nil {
		return err
	}
	respond.JSON(w, 200, map[string]bool{"logged_out": true})
	return nil
}
