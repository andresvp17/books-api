package main

import (
	"books-api/internal/auth"
	"books-api/internal/env"
	"books-api/internal/factories"
	"bytes"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	testApp *Application
)

func TestMain(m *testing.M) {
	connectionString := "postgres://postgres:123456@localhost:5432/Books?sslmode=disable"
	dbTest, err := sql.Open("postgres", connectionString)

	if err != nil {
		log.Fatal(err)
	}
	defer dbTest.Close()

	dbStorage := factories.DBFactory(dbTest)
	tokenConfig := auth.NewJWTAuthenticator(env.GetString("SECRET_TEST", "FALLBACK"), "booksapi", "booksapi")
	config := Configuration{
		Addr: os.Getenv("ADRR"),
	}

	testApp = &Application{
		Configuration: config,
		Storage:       *dbStorage,
		Auth:          tokenConfig,
	}

	exitcode := m.Run()
	os.Exit(exitcode)
}

func TestHealthEndpoint(t *testing.T) {
	r := testApp.mount()
	rr := httptest.NewRecorder()

	req, err := http.NewRequest("GET", "/v1/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 code, but got %d", rr.Code)
	}
}

func TestGetBookByID(t *testing.T) {
	testURL := fmt.Sprintf("/v1/books/%s", "ac5713d3-8724-4c56-865e-7bbc1362afe4")
	req, _ := http.NewRequest("GET", testURL, nil)

	response := executeRequest(req)

	if response.Code != http.StatusOK {
		t.Errorf("Expected 200 code but got %d. Body: %s", response.Code, response.Body.String())
	}

	contentType := response.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected application/json, got %s", contentType)
	}
}

func TestGetBookByName(t *testing.T) {
	testURL := fmt.Sprintf("/v1/books?name=%s", "berserk")
	req, _ := http.NewRequest("GET", testURL, nil)

	response := executeRequest(req)

	if response.Code != http.StatusOK {
		t.Errorf("expected 200 code but got %d. Body: %s", response.Code, response.Body.String())
	}
}

func TestCreateBook(t *testing.T) {
	payload := []byte(`{"title":"One Piece", "author":"Eiichiro Oda", "first_publish_year":1997}`)

	req, _ := http.NewRequest("POST", "/v1/books", bytes.NewBuffer(payload))
	claims := jwt.MapClaims{
		"sub":  "aece3a7d-9215-4b7b-8663-29e9733baed7",
		"name": "andresvp17",
		"role": "admin",
		"aud":  "booksapi",
		"iss":  "booksapi",
		"exp":  jwt.NewNumericDate(time.Now().Add(time.Hour * 3 * 24)),
		"iat":  jwt.NewNumericDate(time.Now()),
	}

	token, _ := testApp.Auth.GenerateToken(claims)
	req.Header.Set("Authorization", "Bearer "+token)

	response := executeRequest(req)

	if response.Code != http.StatusCreated {
		t.Errorf("expexted 201 Created, got %d. Error: %s", response.Code, response.Body.String())
	}
}

func TestGetUserByEmail(t *testing.T) {
	token, err := aquireAuthToken()
	if err != nil {
		t.Fatal(err)
	}

	req, _ := http.NewRequest("GET", "/v1/users?email=andresvp257@gmail.com", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	response := executeRequest(req)

	if response.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d. Error: %s", response.Code, response.Body.String())
	}
}

func aquireAuthToken() (string, error) {
	claims := jwt.MapClaims{
		"sub":  "aece3a7d-9215-4b7b-8663-29e9733baed7",
		"name": "andresvp17",
		"role": "admin",
		"aud":  "booksapi",
		"iss":  "booksapi",
		"exp":  jwt.NewNumericDate(time.Now().Add(time.Hour * 3 * 24)),
		"iat":  jwt.NewNumericDate(time.Now()),
	}

	return testApp.Auth.GenerateToken(claims)
}

func executeRequest(req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	testApp.mount().ServeHTTP(rr, req)

	return rr
}
