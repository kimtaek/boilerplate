package server_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pb "boilerplate/proto/gen/api/v1"
	"boilerplate/server"
	"boilerplate/server/profile"
	"boilerplate/storage"
	"boilerplate/storage/db"
	"boilerplate/storage/db/migrations"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/proto"
)

type harness struct {
	t      *testing.T
	server *server.Server
	driver storage.SQLDriver
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	root, err := filepath.Abs("../data")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "http-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	driver, err := db.NewDBDriver("sqlite", filepath.Join(dir, "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDriver := driver.(storage.SQLDriver)
	if err := migrations.Apply(context.Background(), sqlDriver); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port - 1
	listener.Close()
	p := &profile.Profile{Driver: "sqlite", Port: port, Addr: "127.0.0.1", Mode: "dev", JWTSecret: strings.Repeat("a", 32), Data: filepath.Join(dir, "files")}
	s, err := server.NewServer(context.Background(), p, storage.New(driver))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Shutdown(context.Background()) })
	return &harness{t: t, server: s, driver: sqlDriver}
}
func (h *harness) request(method, path, token string, body any, want int) map[string]any {
	h.t.Helper()
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			h.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	h.server.GetEcho().ServeHTTP(response, req)
	if response.Code != want {
		h.t.Fatalf("%s %s: got %d, want %d: %s", method, path, response.Code, want, response.Body.String())
	}
	var result map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		h.t.Fatal(err)
	}
	for _, forbidden := range []string{"passwordHash", "password_hash", "token_hash"} {
		if strings.Contains(response.Body.String(), forbidden) {
			h.t.Fatalf("response exposed %s", forbidden)
		}
	}
	return result
}
func (h *harness) register(email string) string {
	h.t.Helper()
	result := h.request("POST", "/api/v1/auth/register", "", map[string]string{"email": email, "password": "correct-password", "username": "Member"}, 200)
	return result["user"].(map[string]any)["id"].(string)
}
func (h *harness) login(email string) string {
	h.t.Helper()
	result := h.request("POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": "correct-password"}, 200)
	return result["token"].(string)
}
func (h *harness) admin() string {
	h.t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.DefaultCost)
	if err != nil {
		h.t.Fatal(err)
	}
	_, err = h.driver.CreateUser(context.Background(), &storage.User{Email: "admin@example.test", Username: "Admin", PasswordHash: string(hash), Status: 1}, "admin")
	if err != nil {
		h.t.Fatal(err)
	}
	return h.login("admin@example.test")
}

func TestJWTRegistrationPermissionsAndRevocation(t *testing.T) {
	h := newHarness(t)
	h.request("GET", "/healthz", "", nil, 200)
	h.request("GET", "/api/v1/users", "", nil, 401)
	h.request("POST", "/api/v1/auth/register", "", map[string]string{"email": "bad", "password": "short", "username": "X"}, 400)
	id := h.register("member@example.test")
	h.request("POST", "/api/v1/auth/register", "", map[string]string{"email": "MEMBER@example.test", "password": "correct-password", "username": "X"}, 409)
	h.request("POST", "/api/v1/auth/login", "", map[string]string{"email": "member@example.test", "password": "incorrect-password"}, 401)
	token := h.login("member@example.test")
	h.request("GET", "/api/v1/auth/status", token, nil, 200)
	permissions := h.request("GET", "/api/v1/rbac/current-permission-context", token, nil, 200)
	if permissions["userId"] != id {
		t.Fatal("wrong permission subject")
	}
	h.request("GET", "/api/v1/users", token, nil, 403)
	h.request("GET", "/api/v1/rbac/roles", token, nil, 403)
	claims := jwt.RegisteredClaims{}
	if _, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return []byte(strings.Repeat("a", 32)), nil }); err != nil {
		t.Fatal(err)
	}
	stored, err := h.driver.GetAccessToken(context.Background(), claims.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Hash != storage.HashAccessToken(token) || len(stored.Hash) != 64 || stored.Hash == token {
		t.Fatal("token must be stored as SHA-256 only")
	}
	forged, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(strings.Repeat("b", 32)))
	h.request("GET", "/api/v1/auth/status", forged, nil, 401)
	h.request("POST", "/api/v1/auth/logout", token, map[string]any{}, 200)
	h.request("GET", "/api/v1/auth/status", token, nil, 401)
}

func TestUserCRUDAndRolePermissionChanges(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	memberID := h.register("member@example.test")
	member := h.login("member@example.test")
	created := h.request("POST", "/api/v1/users", admin, map[string]string{"email": "crud@example.test", "username": "CRUD", "password": "correct-password"}, 200)
	id := created["user"].(map[string]any)["id"].(string)
	h.request("GET", "/api/v1/users/"+id, admin, nil, 200)
	h.request("PATCH", "/api/v1/users/"+id, admin, map[string]any{"username": "Updated", "status": "USER_STATUS_ACTIVE"}, 200)
	h.request("GET", "/api/v1/users?limit=0", admin, nil, 200)
	h.request("GET", "/api/v1/users?limit=101", admin, nil, 400)
	h.request("DELETE", "/api/v1/users/"+id, admin, nil, 200)
	h.request("GET", "/api/v1/users/"+id, admin, nil, 404)
	role := h.request("POST", "/api/v1/rbac/roles", admin, map[string]any{"role": map[string]any{"code": "reader", "name": "Reader", "permissions": []string{"users.read", "rbac.context"}}}, 200)
	roleID := role["role"].(map[string]any)["id"].(string)
	h.request("PUT", "/api/v1/rbac/users/"+memberID+"/access", admin, map[string]any{"roleIds": []string{roleID}}, 200)
	h.request("GET", "/api/v1/users", member, nil, 200)
	// An invalid role must roll the whole replacement back.
	h.request("PUT", "/api/v1/rbac/users/"+memberID+"/access", admin, map[string]any{"roleIds": []string{"999999"}}, 404)
	h.request("GET", "/api/v1/users", member, nil, 200)
	h.request("DELETE", "/api/v1/rbac/roles/"+roleID, admin, nil, 400)
	h.request("PUT", "/api/v1/rbac/users/"+memberID+"/access", admin, map[string]any{"roleIds": []string{"2"}}, 200)
	h.request("GET", "/api/v1/users", member, nil, 403)
	h.request("DELETE", "/api/v1/rbac/roles/"+roleID, admin, nil, 200)
	h.request("POST", "/api/v1/rbac/roles", admin, map[string]any{"role": map[string]any{"code": "admin", "name": "Attack"}}, 400)
	h.request("DELETE", "/api/v1/users/1", admin, nil, 400)
	h.request("PATCH", "/api/v1/users/1", admin, map[string]any{"username": "Admin", "status": "USER_STATUS_DISABLED"}, 400)
	h.request("PATCH", "/api/v1/users/"+memberID, admin, map[string]any{"username": "Disabled", "status": "USER_STATUS_DISABLED"}, 200)
	h.request("GET", "/api/v1/auth/status", member, nil, 401)
}

func TestFileRoundTripOwnershipAndTraversal(t *testing.T) {
	h := newHarness(t)
	h.register("one@example.test")
	one := h.login("one@example.test")
	h.register("two@example.test")
	two := h.login("two@example.test")
	for _, name := range []string{"../escape", "..", "a/b", "a\\b"} {
		h.request("POST", "/api/v1/files", one, map[string]any{"name": name, "data": ""}, 400)
	}
	encoded := base64.StdEncoding.EncodeToString([]byte("hello file"))
	result := h.request("POST", "/api/v1/files", one, map[string]any{"name": "hello.txt", "data": encoded}, 200)
	id := result["file"].(map[string]any)["id"].(string)
	download := h.request("GET", "/api/v1/files/"+id, one, nil, 200)
	if download["data"] != encoded {
		t.Fatal("file bytes changed")
	}
	if _, ok := download["file"].(map[string]any)["path"]; ok {
		t.Fatal("filesystem path exposed")
	}
	h.request("GET", "/api/v1/files/"+id, two, nil, 403)
	h.request("DELETE", "/api/v1/files/"+id, two, nil, 403)
	h.request("DELETE", "/api/v1/files/"+id, one, nil, 200)
	h.request("GET", "/api/v1/files/"+id, one, nil, 404)
	entries, err := os.ReadDir(h.server.Profile.Data)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatal("file not removed")
	}
}

func TestGRPCWebRejectsForeignOrigin(t *testing.T) {
	h := newHarness(t)
	req := httptest.NewRequest("POST", "/boilerplate.api.v1.AuthService/SignIn", nil)
	req.Header.Set("Content-Type", "application/grpc-web+proto")
	req.Header.Set("Origin", "https://other.example.test")
	recorder := httptest.NewRecorder()
	h.server.GetEcho().ServeHTTP(recorder, req)
	if recorder.Code != 403 {
		t.Fatalf("foreign origin accepted: %d", recorder.Code)
	}
}

func TestGRPCWebRegistrationUsesSameService(t *testing.T) {
	h := newHarness(t)
	message, err := proto.Marshal(&pb.RegisterRequest{Email: "web@example.test", Password: "correct-password", Username: "Web"})
	if err != nil {
		t.Fatal(err)
	}
	frame := make([]byte, 5+len(message))
	binary.BigEndian.PutUint32(frame[1:5], uint32(len(message)))
	copy(frame[5:], message)
	req := httptest.NewRequest("POST", "/boilerplate.api.v1.AuthService/Register", bytes.NewReader(frame))
	req.Header.Set("Content-Type", "application/grpc-web+proto")
	req.Header.Set("X-Grpc-Web", "1")
	rec := httptest.NewRecorder()
	h.server.GetEcho().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("grpc-web status %d: %s", rec.Code, rec.Body.String())
	}
	data := rec.Body.Bytes()
	if len(data) < 5 || data[0] != 0 {
		t.Fatal("missing grpc-web message")
	}
	length := int(binary.BigEndian.Uint32(data[1:5]))
	if len(data) < 5+length {
		t.Fatal("truncated frame")
	}
	response := &pb.RegisterResponse{}
	if err := proto.Unmarshal(data[5:5+length], response); err != nil {
		t.Fatal(err)
	}
	if response.GetUser().GetEmail() != "web@example.test" {
		t.Fatal("wrong grpc-web service response")
	}
	if !bytes.Contains(data[5+length:], []byte("grpc-status: 0")) {
		t.Fatal("grpc-web trailer did not report success")
	}
	h.login("web@example.test")
}
