// ABOUTME: Session management using Gorilla sessions with secure cookies
// ABOUTME: Provides Set/Get/Delete/Clear operations for session data
package session

import (
	"fmt"
	"net/http"

	"github.com/gorilla/sessions"
)

const sessionName = "staticpub-session"

type Store struct {
	store *sessions.CookieStore
}

func NewStore(secret []byte) *Store {
	store := sessions.NewCookieStore(secret)
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 30, // 30 days
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	return &Store{store: store}
}

func (s *Store) Set(w http.ResponseWriter, r *http.Request, key string, value interface{}) error {
	session, err := s.store.Get(r, sessionName)
	if err != nil {
		return err
	}
	session.Values[key] = value
	return session.Save(r, w)
}

func (s *Store) Get(r *http.Request, key string, dest interface{}) error {
	session, err := s.store.Get(r, sessionName)
	if err != nil {
		return err
	}

	val, ok := session.Values[key]
	if !ok {
		return http.ErrNoCookie
	}

	// Type assertion based on destination type
	switch d := dest.(type) {
	case *int64:
		v, ok := val.(int64)
		if !ok {
			return fmt.Errorf("session value is not int64")
		}
		*d = v
	case *string:
		v, ok := val.(string)
		if !ok {
			return fmt.Errorf("session value is not string")
		}
		*d = v
	default:
		return fmt.Errorf("unsupported type")
	}

	return nil
}

func (s *Store) Delete(w http.ResponseWriter, r *http.Request, key string) error {
	session, err := s.store.Get(r, sessionName)
	if err != nil {
		return err
	}
	delete(session.Values, key)
	return session.Save(r, w)
}

func (s *Store) Clear(w http.ResponseWriter, r *http.Request) error {
	session, err := s.store.Get(r, sessionName)
	if err != nil {
		return err
	}
	session.Values = make(map[interface{}]interface{})
	session.Options.MaxAge = -1
	return session.Save(r, w)
}
