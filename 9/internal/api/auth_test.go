package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"userapi/internal/api"
	"userapi/internal/auth"
	"userapi/internal/user"
)

func rawAuthHandler(repo *fakeRepo) http.Handler {
	return api.NewRouter(repo, auth.NewManager(repo), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func doToken(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func registerAndLogin(t *testing.T, h http.Handler, email string) string {
	t.Helper()
	register := `{"name":"New User","email":"` + email + `","age":23,"password":"pass12345"}`
	if res := doToken(h, "POST", "/auth/register", register, ""); res.Code != 201 {
		t.Fatalf("регистрация %s = %d, %s", email, res.Code, res.Body)
	}
	if res := doToken(h, "POST", "/auth/login", `{"email":"`+email+`","password":"wrongPass"}`, ""); res.Code != 401 {
		t.Fatalf("неверный пароль принят: %d", res.Code)
	}
	res := doToken(h, "POST", "/auth/login", `{"email":"`+email+`","password":"pass12345"}`, "")
	if res.Code != 200 {
		t.Fatalf("вход = %d: %s", res.Code, res.Body)
	}
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &login); err != nil || login.Token == "" {
		t.Fatal("нет токена", err)
	}
	return login.Token
}

func TestAuthenticationAndAllRoutes(t *testing.T) {
	repo := newFakeRepo()
	h := rawAuthHandler(repo)
	if rec := doToken(h, "GET", "/users", "", ""); rec.Code != 401 {
		t.Fatalf("GET без токена = %d, ожидается 401", rec.Code)
	}
	if rec := doToken(h, "GET", "/users", "", "bad-token"); rec.Code != 401 {
		t.Fatalf("GET с плохим токеном = %d", rec.Code)
	}
	first := registerAndLogin(t, h, "first@example.com")
	second := registerAndLogin(t, h, "second@example.com")
	if first == second {
		t.Fatal("клиентам выдан одинаковый токен")
	}

	// Все 5 CRUD маршрутов. Созданный через клиент пользователь может войти отдельно.
	created := doToken(h, "POST", "/users", `{"name":"Client Three","email":"third@example.com","age":20,"password":"pass12345"}`, first)
	if created.Code != 201 {
		t.Fatalf("POST = %d, %s", created.Code, created.Body)
	}
	var thirdUser user.User
	if err := json.Unmarshal(created.Body.Bytes(), &thirdUser); err != nil {
		t.Fatal(err)
	}
	if thirdUser.ID < 1 || strings.Contains(created.Body.String(), "pass12345") {
		t.Fatal("некорректное создание")
	}
	third := doToken(h, "POST", "/auth/login", `{"email":"third@example.com","password":"pass12345"}`, "")
	if third.Code != 200 {
		t.Fatalf("вход созданного пользователя = %d", third.Code)
	}
	if res := doToken(h, "GET", "/users", "", second); res.Code != 200 {
		t.Fatalf("GET список = %d", res.Code)
	}
	if res := doToken(h, "GET", "/users/3", "", second); res.Code != 200 {
		t.Fatalf("GET по ID = %d", res.Code)
	}
	if res := doToken(h, "PUT", "/users/3", `{"name":"Updated Client","email":"third@example.com","age":21}`, second); res.Code != 200 {
		t.Fatalf("PUT = %d, %s", res.Code, res.Body)
	}
	if res := doToken(h, "DELETE", "/users/3", "", first); res.Code != 204 {
		t.Fatalf("DELETE = %d", res.Code)
	}
	if res := doToken(h, "GET", "/users/3", "", second); res.Code != 404 {
		t.Fatalf("GET после удаления = %d", res.Code)
	}
	if res := doToken(h, "POST", "/auth/logout", "", first); res.Code != 204 {
		t.Fatalf("logout = %d", res.Code)
	}
	if res := doToken(h, "GET", "/users", "", first); res.Code != 401 {
		t.Fatalf("токен после выхода = %d", res.Code)
	}
	if res := doToken(h, "GET", "/users", "", second); res.Code != 200 {
		t.Fatalf("второй клиент потерял доступ: %d", res.Code)
	}
}

func TestConcurrentClients(t *testing.T) {
	repo := newFakeRepo()
	h := rawAuthHandler(repo)
	a := registerAndLogin(t, h, "a@example.com")
	b := registerAndLogin(t, h, "b@example.com")
	tokens := []string{a, b}
	var wg sync.WaitGroup
	errs := make(chan string, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body := `{"name":"Concurrent User","email":"test` + stringID(i) + `@example.com","age":21}`
			res := doToken(h, "POST", "/users", body, tokens[i%2])
			if res.Code != http.StatusCreated {
				errs <- res.Body.String()
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Errorf("ошибка параллельного клиента: %s", msg)
	}
	res := doToken(h, "GET", "/users", "", b)
	var got struct {
		Meta struct {
			Total int `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Meta.Total != 22 {
		t.Fatalf("параллельных записей = %d, ожидали 22", got.Meta.Total)
	}
}

func stringID(i int) string {
	const digits = "0123456789"
	if i < 10 {
		return string(digits[i])
	}
	return "1" + string(digits[i-10])
}

func TestPasswordValidationAndDuplicate(t *testing.T) {
	h := rawAuthHandler(newFakeRepo())
	bad := doToken(h, "POST", "/auth/register", `{"name":"Test","email":"x@example.com","age":20,"password":"123"}`, "")
	if bad.Code != 422 {
		t.Fatalf("короткий пароль = %d", bad.Code)
	}
	registerAndLogin(t, h, "dup@example.com")
	dup := doToken(h, "POST", "/auth/register", `{"name":"Test","email":"dup@example.com","age":20,"password":"pass12345"}`, "")
	if dup.Code != 409 {
		t.Fatalf("дубликат email = %d", dup.Code)
	}
	if _, _, err := newFakeRepo().Credentials(context.Background(), "missing@example.com"); err == nil {
		t.Fatal("неизвестный email найден")
	}
}
