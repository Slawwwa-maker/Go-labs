package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientLoginBearerCRUDLogout(t *testing.T) {
	var gotToken string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/auth/register":
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"id":3,"name":"Alice","email":"alice@example.com","age":20}`)
		case "/auth/login":
			fmt.Fprint(w, `{"token":"secretToken","user_id":1,"expires_at":"2027-01-01T00:00:00Z"}`)
		case "/auth/logout":
			gotToken = r.Header.Get("Authorization")
			w.WriteHeader(204)
		case "/users":
			gotToken = r.Header.Get("Authorization")
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				fmt.Fprint(w, `{"id":3,"name":"Alice","email":"alice@example.com","age":20}`)
			} else {
				fmt.Fprint(w, `{"data":[],"meta":{"page":1,"limit":20,"total":0,"total_pages":0}}`)
			}
		case "/users/3":
			gotToken = r.Header.Get("Authorization")
			if r.Method == "DELETE" {
				w.WriteHeader(204)
			} else {
				fmt.Fprint(w, `{"id":3,"name":"Alice","email":"alice@example.com","age":20}`)
			}
		default:
			t.Errorf("неизвестный маршрут: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	client := NewClient(srv.URL)
	if _, err := client.Register(UserInput{Name: "Alice", Email: "alice@example.com", Age: 20, Password: "pass12345"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Login("alice@example.com", "pass12345"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.List(1); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Create(UserInput{Name: "Alice", Email: "alice@example.com", Age: 20, Password: "pass12345"}); err != nil {
		t.Fatal(err)
	}
	if gotToken != "Bearer secretToken" {
		t.Fatalf("нет токена в GET: %q", gotToken)
	}
	if _, err := client.Get(3); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Update(3, UserInput{Name: "Alice", Email: "alice@example.com", Age: 20}); err != nil {
		t.Fatal(err)
	}
	if err := client.Delete(3); err != nil {
		t.Fatal(err)
	}
	if err := client.Logout(); err != nil {
		t.Fatal(err)
	}
	if client.token != "" {
		t.Fatal("токен не удален после выхода")
	}
}

func TestClientErrorHandling(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(422)
		fmt.Fprint(w, `{"error":{"code":"validation_failed","message":"некорректные данные","details":{"age":"от 1 до 150"}}}`)
	}))
	defer srv.Close()
	c := NewClient(srv.URL)
	_, err := c.Create(UserInput{Name: "A", Email: "bad", Age: -1})
	if err == nil || !strings.Contains(err.Error(), "422") || !strings.Contains(err.Error(), "age") {
		t.Fatalf("ошибка API обработана неверно: %v", err)
	}
}

func TestDifferentClientsHaveIndependentTokens(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/login" {
			var email string
			// Для теста уникальные токены присваиваются отдельным входам.
			buf := make([]byte, 200)
			n, _ := r.Body.Read(buf)
			if strings.Contains(string(buf[:n]), "one@example.com") {
				email = "one"
			} else {
				email = "two"
			}
			fmt.Fprintf(w, `{"token":"%s","user_id":1,"expires_at":"2027-01-01T00:00:00Z"}`, email)
			return
		}
		fmt.Fprintf(w, `{"data":[],"meta":{"page":1,"limit":20,"total":0,"total_pages":0}}`)
	}))
	defer srv.Close()
	a, b := NewClient(srv.URL), NewClient(srv.URL)
	if _, err := a.Login("one@example.com", "pass12345"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Login("two@example.com", "pass12345"); err != nil {
		t.Fatal(err)
	}
	if a.token != "one" || b.token != "two" {
		t.Fatalf("токены клиентов совпали: %q %q", a.token, b.token)
	}
}
