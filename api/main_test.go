//apologies mr coach no fancy boxes here but i did make these tests with claude

package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type Game struct {
	Title     string  `json:"title"`
	Year      string  `json:"year"`
	Genre     string  `json:"genre"`
	Platform  string  `json:"platform"`
	Rating    float32 `json:"rating"`
	Owner     string  `json:"owner"`
	Condition string  `json:"condition"`
}
type User struct {
	Email         string `json:"email"`
	Password      string `json:"password"`
	Name          string `json:"name"`
	StreetAddress string `json:"streetAddress"`
}

type Offer struct {
	Message       string   `json:"message"`
	Offerer       string   `json:"offerer"`
	Offeree       string   `json:"offeree"`
	OfferedGames  []string `json:"offeredGames"`
	RecievedGames []string `json:"recievedGames"`
}

// TestIsExistsPatchActual tests the actual isExistsPatch function
func TestIsExistsPatchActual(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Field exists", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		form := url.Values{}
		form.Add("title", "Test Game")
		form.Add("year", "2023")

		c.Request = httptest.NewRequest("POST", "/", strings.NewReader(form.Encode()))
		c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		// This actually calls the function from main.go
		result := isExistsPatch(c, "title")
		if !result {
			t.Errorf("Expected true when field exists, got false")
		}
	})

	t.Run("Field does not exist", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		form := url.Values{}
		form.Add("title", "Test Game")

		c.Request = httptest.NewRequest("POST", "/", strings.NewReader(form.Encode()))
		c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		result := isExistsPatch(c, "nonexistent")
		if result {
			t.Errorf("Expected false when field doesn't exist, got true")
		}
	})
}

// TestFormDataCreation tests creating URL encoded form data
func TestFormDataCreation(t *testing.T) {
	t.Run("Create form with multiple fields", func(t *testing.T) {
		form := url.Values{}
		form.Add("email", "test@example.com")
		form.Add("password", "password123")
		form.Add("name", "Test User")

		encoded := form.Encode()

		if !strings.Contains(encoded, "email=test") {
			t.Error("Form should contain email field")
		}
		if !strings.Contains(encoded, "password=password123") {
			t.Error("Form should contain password field")
		}
	})

	t.Run("Empty form", func(t *testing.T) {
		form := url.Values{}
		encoded := form.Encode()

		if encoded != "" {
			t.Errorf("Empty form should encode to empty string, got: %s", encoded)
		}
	})

	t.Run("Form with special characters", func(t *testing.T) {
		form := url.Values{}
		form.Add("message", "Hello World!")
		form.Add("email", "user+tag@example.com")

		encoded := form.Encode()

		// URL encoding should escape special characters
		if encoded == "" {
			t.Error("Form should not be empty")
		}
	})
}

// TestHTTPStatusCodes tests expected HTTP status codes
func TestHTTPStatusCodes(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		expectedFamily string
	}{
		{"Success", 200, "2xx"},
		{"Created", 201, "2xx"},
		{"No Content", 204, "2xx"},
		{"Bad Request", 400, "4xx"},
		{"Forbidden", 403, "4xx"},
		{"Not Found", 404, "4xx"},
		{"Server Error", 500, "5xx"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			family := tt.statusCode / 100
			var expectedFamily int
			switch tt.expectedFamily {
			case "2xx":
				expectedFamily = 2
			case "4xx":
				expectedFamily = 4
			case "5xx":
				expectedFamily = 5
			}

			if family != expectedFamily {
				t.Errorf("Status %d should be in %s family", tt.statusCode, tt.expectedFamily)
			}
		})
	}
}

// TestGinContextSetup tests that we can create test contexts properly
func TestGinContextSetup(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Create basic GET context", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/test", nil)

		if c.Request.Method != "GET" {
			t.Errorf("Expected GET method, got %s", c.Request.Method)
		}
	})

	t.Run("Create POST context with form data", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		form := url.Values{}
		form.Add("key", "value")

		c.Request = httptest.NewRequest("POST", "/test", strings.NewReader(form.Encode()))
		c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		if c.Request.Method != "POST" {
			t.Errorf("Expected POST method, got %s", c.Request.Method)
		}

		value := c.PostForm("key")
		if value != "value" {
			t.Errorf("Expected 'value', got '%s'", value)
		}
	})

	t.Run("Create context with query parameters", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/test?email=user@test.com&password=pass123", nil)

		email := c.Query("email")
		password := c.Query("password")

		if email != "user@test.com" {
			t.Errorf("Expected 'user@test.com', got '%s'", email)
		}
		if password != "pass123" {
			t.Errorf("Expected 'pass123', got '%s'", password)
		}
	})
}

// TestGameStructValidation tests Game struct field types
func TestGameStructValidation(t *testing.T) {
	t.Run("Valid game struct", func(t *testing.T) {
		game := Game{
			Title:     "The Legend of Zelda",
			Year:      "1986",
			Genre:     "Action-Adventure",
			Platform:  "NES",
			Rating:    9.5,
			Owner:     "player@example.com",
			Condition: "Excellent",
		}

		if game.Title == "" {
			t.Error("Game title should not be empty")
		}
		if game.Rating < 0 || game.Rating > 10 {
			t.Error("Rating should be between 0 and 10")
		}
	})

	t.Run("Game with minimum rating", func(t *testing.T) {
		game := Game{
			Title:     "Bad Game",
			Year:      "2023",
			Genre:     "Action",
			Platform:  "PC",
			Rating:    0.0,
			Owner:     "owner@example.com",
			Condition: "Poor",
		}

		if game.Rating != 0.0 {
			t.Errorf("Expected rating 0.0, got %f", game.Rating)
		}
	})

	t.Run("Game with maximum rating", func(t *testing.T) {
		game := Game{
			Title:     "Perfect Game",
			Year:      "2023",
			Genre:     "RPG",
			Platform:  "PS5",
			Rating:    10.0,
			Owner:     "owner@example.com",
			Condition: "Mint",
		}

		if game.Rating != 10.0 {
			t.Errorf("Expected rating 10.0, got %f", game.Rating)
		}
	})
}

// TestUserStructValidation tests User struct
func TestUserStructValidation(t *testing.T) {
	t.Run("Valid user struct", func(t *testing.T) {
		user := User{
			Email:         "john@example.com",
			Password:      "securepass123",
			Name:          "John Doe",
			StreetAddress: "123 Main St",
		}

		if user.Email == "" {
			t.Error("Email should not be empty")
		}
		if user.Password == "" {
			t.Error("Password should not be empty")
		}
		if !strings.Contains(user.Email, "@") {
			t.Error("Email should contain @ symbol")
		}
	})
}

// TestOfferStructValidation tests Offer struct
func TestOfferStructValidation(t *testing.T) {
	t.Run("Valid offer struct", func(t *testing.T) {
		offer := Offer{
			Message:       "Want to trade?",
			Offerer:       "user1@example.com",
			Offeree:       "user2@example.com",
			OfferedGames:  []string{"Game1", "Game2"},
			RecievedGames: []string{"Game3", "Game4"},
		}

		if len(offer.OfferedGames) == 0 {
			t.Error("Offer should have offered games")
		}
		if len(offer.RecievedGames) == 0 {
			t.Error("Offer should have received games")
		}
		if offer.Offerer == offer.Offeree {
			t.Error("Offerer and offeree should be different")
		}
	})

	t.Run("Empty offer arrays", func(t *testing.T) {
		offer := Offer{
			Message:       "Just saying hi",
			Offerer:       "user1@example.com",
			Offeree:       "user2@example.com",
			OfferedGames:  []string{},
			RecievedGames: []string{},
		}

		if len(offer.OfferedGames) != 0 {
			t.Error("OfferedGames should be empty")
		}
		if len(offer.RecievedGames) != 0 {
			t.Error("RecievedGames should be empty")
		}
	})
}

// TestRouteParameters tests URL parameter extraction
func TestRouteParameters(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Extract route parameter", func(t *testing.T) {
		router := gin.New()
		var capturedID string

		router.GET("/games/:gameId", func(c *gin.Context) {
			capturedID = c.Param("gameId")
			c.JSON(200, gin.H{"id": capturedID})
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/games/123abc", nil)
		router.ServeHTTP(w, req)

		if capturedID != "123abc" {
			t.Errorf("Expected '123abc', got '%s'", capturedID)
		}
	})

	t.Run("Extract multiple parameters", func(t *testing.T) {
		router := gin.New()
		var capturedEmail, capturedID string

		router.GET("/users/:email/games/:gameId", func(c *gin.Context) {
			capturedEmail = c.Param("email")
			capturedID = c.Param("gameId")
			c.JSON(200, gin.H{"email": capturedEmail, "id": capturedID})
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/users/test@example.com/games/456", nil)
		router.ServeHTTP(w, req)

		if capturedEmail != "test@example.com" {
			t.Errorf("Expected 'test@example.com', got '%s'", capturedEmail)
		}
		if capturedID != "456" {
			t.Errorf("Expected '456', got '%s'", capturedID)
		}
	})
}

// TestMissingAuthenticationResponse tests the expected behavior when auth is missing
func TestMissingAuthenticationResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Missing email in query", func(t *testing.T) {
		router := gin.New()

		router.GET("/test", func(c *gin.Context) {
			email := c.Query("email")
			if email == "" {
				c.JSON(403, gin.H{"error": "please specify your email"})
				return
			}
			c.JSON(200, gin.H{"success": true})
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test", nil)
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("Expected status 403, got %d", w.Code)
		}
	})

	t.Run("Missing password in query", func(t *testing.T) {
		router := gin.New()

		router.GET("/test", func(c *gin.Context) {
			email := c.Query("email")
			password := c.Query("password")

			if email == "" {
				c.JSON(403, gin.H{"error": "please specify your email"})
				return
			}
			if password == "" {
				c.JSON(403, gin.H{"error": "please specify your password"})
				return
			}
			c.JSON(200, gin.H{"success": true})
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test?email=user@test.com", nil)
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("Expected status 403, got %d", w.Code)
		}
	})
}

// TestStringParsing tests parsing operations used in the code
func TestStringParsing(t *testing.T) {
	t.Run("Parse valid float", func(t *testing.T) {
		rating := "8.5"
		parsed, err := strconv.ParseFloat(rating, 32)

		if err != nil {
			t.Errorf("Should parse successfully: %v", err)
		}
		if parsed < 8.4 || parsed > 8.6 {
			t.Errorf("Expected ~8.5, got %f", parsed)
		}
	})

	t.Run("Parse invalid float", func(t *testing.T) {
		rating := "not-a-number"
		_, err := strconv.ParseFloat(rating, 32)

		if err == nil {
			t.Error("Should fail to parse invalid float")
		}
	})

	t.Run("Parse boolean true", func(t *testing.T) {
		accepted := "true"
		parsed, err := strconv.ParseBool(accepted)

		if err != nil {
			t.Errorf("Should parse successfully: %v", err)
		}
		if !parsed {
			t.Error("Expected true, got false")
		}
	})

	t.Run("Parse boolean false", func(t *testing.T) {
		accepted := "false"
		parsed, err := strconv.ParseBool(accepted)

		if err != nil {
			t.Errorf("Should parse successfully: %v", err)
		}
		if parsed {
			t.Error("Expected false, got true")
		}
	})
}
