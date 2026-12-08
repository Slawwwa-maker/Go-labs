package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"userapi/internal/api"
	"userapi/internal/auth"
	"userapi/internal/user"
)

type fakeRepo struct {
	mu        sync.Mutex
	users     map[int64]user.User
	nextID    int64
	passwords map[int64]string
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{users: map[int64]user.User{}, passwords: map[int64]string{}, nextID: 1}
}

func (f *fakeRepo) emailTaken(email string, exceptID int64) bool {
	for _, u := range f.users {
		if u.Email == email && u.ID != exceptID {
			return true
		}
	}
	return false
}

func (f *fakeRepo) List(_ context.Context, p user.ListParams) ([]user.User, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []user.User
	for _, u := range f.users {
		if p.Name != "" && !strings.Contains(strings.ToLower(u.Name), strings.ToLower(p.Name)) {
			continue
		}
		if p.Age != nil && u.Age != *p.Age {
			continue
		}
		if p.MinAge != nil && u.Age < *p.MinAge {
			continue
		}
		if p.MaxAge != nil && u.Age > *p.MaxAge {
			continue
		}
		all = append(all, u)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	total := len(all)
	if p.Offset >= total {
		return nil, total, nil
	}
	end := p.Offset + p.Limit
	if end > total {
		end = total
	}
	return all[p.Offset:end], total, nil
}

func (f *fakeRepo) Get(_ context.Context, id int64) (user.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return u, nil
}

func (f *fakeRepo) Create(_ context.Context, in user.Input) (user.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.emailTaken(in.Email, 0) {
		return user.User{}, user.ErrEmailTaken
	}
	now := time.Now()
	u := user.User{ID: f.nextID, Name: in.Name, Email: in.Email, Age: in.Age, CreatedAt: now, UpdatedAt: now}
	f.users[u.ID] = u
	f.nextID++
	return u, nil
}

func (f *fakeRepo) Update(_ context.Context, id int64, in user.Input) (user.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	if f.emailTaken(in.Email, id) {
		return user.User{}, user.ErrEmailTaken
	}
	u.Name, u.Email, u.Age, u.UpdatedAt = in.Name, in.Email, in.Age, time.Now()
	f.users[id] = u
	return u, nil
}

func (f *fakeRepo) Delete(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.users[id]; !ok {
		return user.ErrNotFound
	}
	delete(f.users, id)
	delete(f.passwords, id)
	return nil
}

// Методы учетных данных используются авторизацией в тестах, без PostgreSQL.
func (f *fakeRepo) CreateWithPassword(ctx context.Context, in user.Input, hash string) (user.User, error) {
	u, err := f.Create(ctx, in)
	if err != nil {
		return u, err
	}
	f.mu.Lock()
	f.passwords[u.ID] = hash
	f.mu.Unlock()
	return u, nil
}

func (f *fakeRepo) Credentials(_ context.Context, email string) (int64, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, u := range f.users {
		if u.Email == email {
			return u.ID, f.passwords[u.ID], nil
		}
	}
	return 0, "", user.ErrNotFound
}

// Автоматический токен добавляется только к старым тестам API лабораторной №8.
type legacyAuthedHandler struct {
	inner http.Handler
	token string
	csrf  string
}

func (h legacyAuthedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") == "" {
		r.Header.Set("Authorization", "Bearer "+h.token)
		r.Header.Set("X-CSRF-Token", h.csrf)
	}
	h.inner.ServeHTTP(w, r)
}

// ---------- помощники ----------

func newServer(t *testing.T) http.Handler {
	t.Setenv("ADMIN_USER_ID", "1")
	t.Helper()
	repo := newFakeRepo()
	seed := []user.Input{
		{Name: "Alice", Email: "alice@example.com", Age: 30},
		{Name: "Bob", Email: "bob@example.com", Age: 25},
		{Name: "Alicia", Email: "alicia@example.com", Age: 41},
		{Name: "Carol", Email: "carol@example.com", Age: 19},
		{Name: "Dave", Email: "dave@example.com", Age: 52},
	}
	for _, in := range seed {
		if _, err := repo.Create(context.Background(), in); err != nil {
			t.Fatal(err)
		}
	}
	hash, err := auth.HashPassword("testpassword")
	if err != nil {
		t.Fatal(err)
	}
	repo.passwords[1] = hash
	manager := auth.NewManager(repo)
	token, sess, err := manager.Login(context.Background(), "alice@example.com", "testpassword")
	if err != nil {
		t.Fatal(err)
	}
	return legacyAuthedHandler{
		inner: api.NewRouter(repo, manager, slog.New(slog.NewTextHandler(io.Discard, nil))),
		token: token, csrf: sess.CSRF,
	}
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type errResp struct {
	Error struct {
		Code    string            `json:"code"`
		Message string            `json:"message"`
		Details map[string]string `json:"details"`
	} `json:"error"`
}

type listResp struct {
	Data []user.User `json:"data"`
	Meta struct {
		Page       int `json:"page"`
		Limit      int `json:"limit"`
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"meta"`
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("не удалось разобрать ответ %q: %v", rec.Body.String(), err)
	}
	return v
}

// ---------- GET /users ----------

func TestListUsers(t *testing.T) {
	h := newServer(t)

	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantLen    int
		wantTotal  int
		wantPages  int
		wantFirst  string
	}{
		{"по умолчанию", "", 200, 5, 5, 1, "Alice"},
		{"вторая страница", "?limit=2&page=2", 200, 2, 5, 3, "Alicia"},
		{"последняя страница", "?limit=2&page=3", 200, 1, 5, 3, "Dave"},
		{"страница за пределами", "?page=10", 200, 0, 5, 1, ""},
		{"поиск по имени", "?name=ali", 200, 2, 2, 1, "Alice"},
		{"поиск без учёта регистра", "?name=ALI", 200, 2, 2, 1, "Alice"},
		{"имя не найдено", "?name=zzz", 200, 0, 0, 0, ""},
		{"точный возраст", "?age=25", 200, 1, 1, 1, "Bob"},
		{"диапазон возраста", "?min_age=30&max_age=45", 200, 2, 2, 1, "Alice"},
		{"фильтр + пагинация", "?min_age=20&limit=2", 200, 2, 4, 2, "Alice"},
		{"page=0", "?page=0", 422, 0, 0, 0, ""},
		{"limit слишком большой", "?limit=1000", 422, 0, 0, 0, ""},
		{"age не число", "?age=abc", 422, 0, 0, 0, ""},
		{"min_age > max_age", "?min_age=50&max_age=10", 422, 0, 0, 0, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, http.MethodGet, "/users"+tc.query, "")
			if rec.Code != tc.wantStatus {
				t.Fatalf("статус = %d, ожидали %d; тело: %s", rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.wantStatus != 200 {
				if e := decode[errResp](t, rec); e.Error.Code != "validation_failed" {
					t.Errorf("code = %q", e.Error.Code)
				}
				return
			}
			res := decode[listResp](t, rec)
			if len(res.Data) != tc.wantLen {
				t.Errorf("элементов = %d, ожидали %d", len(res.Data), tc.wantLen)
			}
			if res.Meta.Total != tc.wantTotal || res.Meta.TotalPages != tc.wantPages {
				t.Errorf("meta = %+v, ожидали total=%d pages=%d", res.Meta, tc.wantTotal, tc.wantPages)
			}
			if tc.wantFirst != "" && res.Data[0].Name != tc.wantFirst {
				t.Errorf("первый = %q, ожидали %q", res.Data[0].Name, tc.wantFirst)
			}
		})
	}
}

func TestListUsersEmptyIsArray(t *testing.T) {
	rec := do(t, newServer(t), http.MethodGet, "/users?name=zzz", "")
	if !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Errorf("ожидали пустой массив, получили %s", rec.Body)
	}
}

// ---------- GET /users/{id} ----------

func TestGetUser(t *testing.T) {
	h := newServer(t)
	tests := []struct {
		name     string
		path     string
		want     int
		wantCode string
	}{
		{"существующий", "/users/1", 200, ""},
		{"не найден", "/users/999", 404, "not_found"},
		{"id не число", "/users/abc", 400, "invalid_id"},
		{"отрицательный id", "/users/-5", 400, "invalid_id"},
		{"нулевой id", "/users/0", 400, "invalid_id"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, http.MethodGet, tc.path, "")
			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидали %d; тело: %s", rec.Code, tc.want, rec.Body)
			}
			if tc.wantCode == "" {
				if u := decode[user.User](t, rec); u.ID != 1 || u.Name != "Alice" {
					t.Errorf("неожиданный пользователь: %+v", u)
				}
			} else if e := decode[errResp](t, rec); e.Error.Code != tc.wantCode {
				t.Errorf("code = %q, ожидали %q", e.Error.Code, tc.wantCode)
			}
		})
	}
}

// ---------- POST /users ----------

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		want       int
		wantCode   string
		wantFields []string
	}{
		{"успех", `{"name":"Eve","email":"eve@example.com","age":28}`, 201, "", nil},
		{"нормализация email и имени", `{"name":"  Eve  ","email":" EVE@Example.com ","age":28}`, 201, "", nil},
		{"дубликат email", `{"name":"Alice 2","email":"alice@example.com","age":20}`, 409, "email_taken", nil},
		{"пустое имя", `{"name":"","email":"x@example.com","age":20}`, 422, "validation_failed", []string{"name"}},
		{"короткое имя", `{"name":"A","email":"x@example.com","age":20}`, 422, "validation_failed", []string{"name"}},
		{"плохой email", `{"name":"Eve","email":"not-an-email","age":20}`, 422, "validation_failed", []string{"email"}},
		{"email с именем", `{"name":"Eve","email":"Eve <eve@example.com>","age":20}`, 422, "validation_failed", []string{"email"}},
		{"возраст 0", `{"name":"Eve","email":"x@example.com","age":0}`, 422, "validation_failed", []string{"age"}},
		{"возраст 200", `{"name":"Eve","email":"x@example.com","age":200}`, 422, "validation_failed", []string{"age"}},
		{"несколько ошибок", `{"name":"","email":"bad","age":-1}`, 422, "validation_failed", []string{"name", "email", "age"}},
		{"поле age отсутствует", `{"name":"Eve","email":"x@example.com"}`, 422, "validation_failed", []string{"age"}},
		{"битый JSON", `{"name":`, 400, "invalid_json", nil},
		{"неверный тип поля", `{"name":"Eve","email":"x@example.com","age":"тридцать"}`, 400, "invalid_json", nil},
		{"неизвестное поле", `{"name":"Eve","email":"x@example.com","age":20,"admin":true}`, 400, "invalid_json", nil},
		{"лишние данные после JSON", `{"name":"Eve","email":"x@example.com","age":20}{}`, 400, "invalid_json", nil},
		{"пустое тело", ``, 400, "empty_body", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newServer(t)
			rec := do(t, h, http.MethodPost, "/users", tc.body)
			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидали %d; тело: %s", rec.Code, tc.want, rec.Body)
			}
			if tc.want == 201 {
				u := decode[user.User](t, rec)
				if u.ID != 6 || u.Name != "Eve" || u.Email != "eve@example.com" {
					t.Errorf("неожиданный пользователь: %+v", u)
				}
				if loc := rec.Header().Get("Location"); loc != "/users/6" {
					t.Errorf("Location = %q", loc)
				}
				return
			}
			e := decode[errResp](t, rec)
			if e.Error.Code != tc.wantCode {
				t.Errorf("code = %q, ожидали %q", e.Error.Code, tc.wantCode)
			}
			for _, f := range tc.wantFields {
				if _, ok := e.Error.Details[f]; !ok {
					t.Errorf("нет ошибки для поля %q: %v", f, e.Error.Details)
				}
			}
		})
	}
}

// ---------- PUT /users/{id} ----------

func TestUpdateUser(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		body     string
		want     int
		wantCode string
	}{
		{"успех", "/users/1", `{"name":"Alice Smith","email":"alice@example.com","age":31}`, 200, ""},
		{"смена email на свободный", "/users/1", `{"name":"Alice","email":"new@example.com","age":30}`, 200, ""},
		{"не найден", "/users/999", `{"name":"Ghost","email":"g@example.com","age":30}`, 404, "not_found"},
		{"email занят другим", "/users/1", `{"name":"Alice","email":"bob@example.com","age":30}`, 409, "email_taken"},
		{"невалидные данные", "/users/1", `{"name":"A","email":"bad","age":0}`, 422, "validation_failed"},
		{"битый JSON", "/users/1", `{`, 400, "invalid_json"},
		{"плохой id", "/users/abc", `{"name":"Alice","email":"a@example.com","age":30}`, 400, "invalid_id"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newServer(t)
			rec := do(t, h, http.MethodPut, tc.path, tc.body)
			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидали %d; тело: %s", rec.Code, tc.want, rec.Body)
			}
			if tc.want == 200 {
				got := decode[user.User](t, rec)
				check := decode[user.User](t, do(t, h, http.MethodGet, "/users/1", ""))
				if got.Name != check.Name || got.Email != check.Email || got.Age != check.Age {
					t.Errorf("изменения не сохранились: ответ %+v, в хранилище %+v", got, check)
				}
				return
			}
			if e := decode[errResp](t, rec); e.Error.Code != tc.wantCode {
				t.Errorf("code = %q, ожидали %q", e.Error.Code, tc.wantCode)
			}
		})
	}
}

// ---------- DELETE /users/{id} ----------

func TestDeleteUser(t *testing.T) {
	h := newServer(t)

	if rec := do(t, h, http.MethodDelete, "/users/2", ""); rec.Code != 204 || rec.Body.Len() != 0 {
		t.Fatalf("статус = %d, тело = %q; ожидали 204 без тела", rec.Code, rec.Body)
	}
	if rec := do(t, h, http.MethodGet, "/users/2", ""); rec.Code != 404 {
		t.Errorf("после удаления GET вернул %d, ожидали 404", rec.Code)
	}
	if rec := do(t, h, http.MethodDelete, "/users/2", ""); rec.Code != 404 {
		t.Errorf("повторное удаление вернуло %d, ожидали 404", rec.Code)
	}
	if rec := do(t, h, http.MethodDelete, "/users/abc", ""); rec.Code != 400 {
		t.Errorf("DELETE /users/abc вернул %d, ожидали 400", rec.Code)
	}
	if res := decode[listResp](t, do(t, h, http.MethodGet, "/users", "")); res.Meta.Total != 4 {
		t.Errorf("total = %d, ожидали 4", res.Meta.Total)
	}
}

// ---------- прочее ----------

func TestMethodNotAllowed(t *testing.T) {
	if rec := do(t, newServer(t), http.MethodPatch, "/users/1", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("PATCH вернул %d, ожидали 405", rec.Code)
	}
}
