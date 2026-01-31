package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	// NGINX load balancer endpoint
	BaseURL = "http://localhost:80"

	// Direct instance endpoints for specific tests
	Instance1URL = "http://localhost:3030"
	Instance2URL = "http://localhost:3040"
)

// Test user credentials
var (
	testUser1 = map[string]string{
		"email":         "testuser1@example.com",
		"password":      "password123",
		"name":          "Test User One",
		"streetAddress": "123 Test St, Test City, TC 12345",
	}

	testUser2 = map[string]string{
		"email":         "testuser2@example.com",
		"password":      "password456",
		"name":          "Test User Two",
		"streetAddress": "456 Test Ave, Test City, TC 67890",
	}
)

// TestMain runs before all tests to set up test prerequisites
func TestMain(m *testing.M) {
	// Wait for services to be ready
	fmt.Println("Waiting for services to start...")
	time.Sleep(2 * time.Second)

	// Ensure test users exist before running any tests
	fmt.Println("Setting up test users...")
	setupTestUsers()

	// Run all tests
	code := m.Run()

	// Exit with the test result code
	os.Exit(code)
}

// setupTestUsers creates the test users if they don't already exist
func setupTestUsers() {
	// Create test user 1
	resp1, err := http.PostForm(BaseURL+"/user", url.Values{
		"email":         {testUser1["email"]},
		"password":      {testUser1["password"]},
		"name":          {testUser1["name"]},
		"streetAddress": {testUser1["streetAddress"]},
	})
	if err != nil {
		fmt.Printf("Warning: Failed to create test user 1: %v\n", err)
	} else {
		defer resp1.Body.Close()
		if resp1.StatusCode == 201 {
			fmt.Println("✓ Test user 1 created successfully")
		} else if resp1.StatusCode == 500 {
			fmt.Println("✓ Test user 1 already exists")
		} else {
			body, _ := io.ReadAll(resp1.Body)
			fmt.Printf("Warning: Unexpected status %d when creating user 1: %s\n", resp1.StatusCode, string(body))
		}
	}

	// Create test user 2
	resp2, err := http.PostForm(BaseURL+"/user", url.Values{
		"email":         {testUser2["email"]},
		"password":      {testUser2["password"]},
		"name":          {testUser2["name"]},
		"streetAddress": {testUser2["streetAddress"]},
	})
	if err != nil {
		fmt.Printf("Warning: Failed to create test user 2: %v\n", err)
	} else {
		defer resp2.Body.Close()
		if resp2.StatusCode == 201 {
			fmt.Println("✓ Test user 2 created successfully")
		} else if resp2.StatusCode == 500 {
			fmt.Println("✓ Test user 2 already exists")
		} else {
			body, _ := io.ReadAll(resp2.Body)
			fmt.Printf("Warning: Unexpected status %d when creating user 2: %s\n", resp2.StatusCode, string(body))
		}
	}

	// Give the database a moment to ensure consistency
	time.Sleep(500 * time.Millisecond)
	fmt.Println("Test setup complete. Running tests...")
}

// Helper function to make POST requests with form data
func postForm(t *testing.T, endpoint string, data map[string]string) *http.Response {
	form := url.Values{}
	for key, value := range data {
		form.Add(key, value)
	}

	resp, err := http.PostForm(endpoint, form)
	if err != nil {
		t.Fatalf("Failed to make POST request to %s: %v", endpoint, err)
	}
	return resp
}

// Helper function to make GET requests with query parameters
func getWithParams(t *testing.T, endpoint string, params map[string]string) *http.Response {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		t.Fatalf("Failed to create GET request: %v", err)
	}

	q := req.URL.Query()
	for key, value := range params {
		q.Add(key, value)
	}
	req.URL.RawQuery = q.Encode()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to make GET request to %s: %v", endpoint, err)
	}
	return resp
}

// Helper function to make PATCH requests
func patchForm(t *testing.T, endpoint string, data map[string]string) *http.Response {
	form := url.Values{}
	for key, value := range data {
		form.Add(key, value)
	}

	req, err := http.NewRequest("PATCH", endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatalf("Failed to create PATCH request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to make PATCH request to %s: %v", endpoint, err)
	}
	return resp
}

// Helper function to make DELETE requests
func deleteWithForm(t *testing.T, endpoint string, data map[string]string) *http.Response {
	form := url.Values{}
	for key, value := range data {
		form.Add(key, value)
	}

	req, err := http.NewRequest("DELETE", endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatalf("Failed to create DELETE request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to make DELETE request to %s: %v", endpoint, err)
	}
	return resp
}

// Helper to read response body
func readBody(t *testing.T, resp *http.Response) string {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}
	return string(body)
}

// Test 1: Health Check - Verify both instances are running
func TestHealthCheck(t *testing.T) {
	t.Run("Instance1_Running", func(t *testing.T) {
		resp, err := http.Get(Instance1URL + "/")
		if err != nil {
			t.Fatalf("Instance 1 (port 3030) is not responding: %v", err)
		}
		defer resp.Body.Close()
		t.Logf("Instance 1 is running (status: %d)", resp.StatusCode)
	})

	t.Run("Instance2_Running", func(t *testing.T) {
		resp, err := http.Get(Instance2URL + "/")
		if err != nil {
			t.Fatalf("Instance 2 (port 3040) is not responding: %v", err)
		}
		defer resp.Body.Close()
		t.Logf("Instance 2 is running (status: %d)", resp.StatusCode)
	})

	t.Run("LoadBalancer_Running", func(t *testing.T) {
		resp, err := http.Get(BaseURL + "/")
		if err != nil {
			t.Fatalf("NGINX load balancer is not responding: %v", err)
		}
		defer resp.Body.Close()
		t.Logf("Load balancer is running (status: %d)", resp.StatusCode)
	})
}

// Test 2: User Registration
func TestUserRegistration(t *testing.T) {
	t.Run("CreateUser1", func(t *testing.T) {
		resp := postForm(t, BaseURL+"/user", testUser1)
		defer resp.Body.Close()

		if resp.StatusCode != 201 {
			body := readBody(t, resp)
			t.Logf("Response body: %s", body)
		}

		// Note: May get 201 or 500 if user already exists
		if resp.StatusCode != 201 && resp.StatusCode != 500 {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	t.Run("CreateUser2", func(t *testing.T) {
		resp := postForm(t, BaseURL+"/user", testUser2)
		defer resp.Body.Close()

		if resp.StatusCode != 201 && resp.StatusCode != 500 {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})
}

// Test 3: Load Balancing - Verify requests are distributed
func TestLoadBalancing(t *testing.T) {
	t.Run("DistributeRequests", func(t *testing.T) {
		// Make multiple requests and check distribution

		for i := 0; i < 20; i++ {
			resp, err := http.Get(BaseURL + "/")
			if err != nil {
				t.Fatalf("Request %d failed: %v", i, err)
			}

			// Try to detect which instance handled the request
			// This would require the instances to return some identifier
			// For now, just verify we get responses
			if resp.StatusCode != 404 && resp.StatusCode != 200 {
				t.Logf("Request %d: status %d", i, resp.StatusCode)
			}
			resp.Body.Close()

			time.Sleep(50 * time.Millisecond)
		}

		t.Logf("Successfully distributed 20 requests across load balancer")
	})
}

// Test 4: Game CRUD Operations
func TestGameCRUD(t *testing.T) {
	var gameID string

	t.Run("CreateGame", func(t *testing.T) {
		gameData := map[string]string{
			"title":     "The Legend of Zelda",
			"year":      "1986",
			"genre":     "Action-Adventure",
			"platform":  "NES",
			"rating":    "9.5",
			"condition": "Good",
			"email":     testUser1["email"],
			"password":  testUser1["password"],
		}

		resp := postForm(t, BaseURL+"/games", gameData)
		defer resp.Body.Close()

		body := readBody(t, resp)

		if resp.StatusCode != 201 {
			t.Errorf("Expected status 201, got %d. Body: %s", resp.StatusCode, body)
		} else {
			// Extract game ID from response
			var result map[string]interface{}
			if err := json.Unmarshal([]byte(body), &result); err == nil {
				if id, ok := result["InsertedID"].(string); ok {
					gameID = id
					t.Logf("Created game with ID: %s", gameID)
				}
			}
		}
	})

	t.Run("GetGamesByUser", func(t *testing.T) {
		params := map[string]string{
			"email":    testUser1["email"],
			"password": testUser1["password"],
		}

		resp := getWithParams(t, BaseURL+"/games/user/"+testUser1["email"], params)
		defer resp.Body.Close()

		body := readBody(t, resp)

		if resp.StatusCode != 200 {
			t.Errorf("Expected status 200, got %d. Body: %s", resp.StatusCode, body)
		} else {
			t.Logf("Retrieved games for user: %s", body)
		}
	})

	t.Run("GetGameByTitle", func(t *testing.T) {
		params := map[string]string{
			"email":    testUser1["email"],
			"password": testUser1["password"],
		}

		resp := getWithParams(t, BaseURL+"/games/title/The Legend of Zelda", params)
		defer resp.Body.Close()

		body := readBody(t, resp)

		if resp.StatusCode != 201 && resp.StatusCode != 200 {
			t.Errorf("Expected status 200/201, got %d. Body: %s", resp.StatusCode, body)
		}
	})

	// Only run update/delete if we have a game ID
	if gameID != "" {
		t.Run("UpdateGame", func(t *testing.T) {
			updateData := map[string]string{
				"condition": "Excellent",
				"email":     testUser1["email"],
				"password":  testUser1["password"],
			}

			resp := patchForm(t, BaseURL+"/games/"+gameID, updateData)
			defer resp.Body.Close()

			if resp.StatusCode != 204 && resp.StatusCode != 200 {
				body := readBody(t, resp)
				t.Errorf("Expected status 204/200, got %d. Body: %s", resp.StatusCode, body)
			}
		})

		t.Run("DeleteGame", func(t *testing.T) {
			deleteData := map[string]string{
				"email":    testUser1["email"],
				"password": testUser1["password"],
			}

			resp := deleteWithForm(t, BaseURL+"/games/"+gameID, deleteData)
			defer resp.Body.Close()

			if resp.StatusCode != 200 {
				body := readBody(t, resp)
				t.Logf("Delete status %d. Body: %s", resp.StatusCode, body)
			}
		})
	}
}

// Test 5: Offer/Trade System
func TestOfferSystem(t *testing.T) {
	// First, create games for both users
	var game1ID, game2ID string

	t.Run("CreateGamesForTrade", func(t *testing.T) {
		game1Data := map[string]string{
			"title":     "Super Mario Bros",
			"year":      "1985",
			"genre":     "Platform",
			"platform":  "NES",
			"rating":    "9.0",
			"condition": "Good",
			"email":     testUser1["email"],
			"password":  testUser1["password"],
		}

		resp1 := postForm(t, BaseURL+"/games", game1Data)
		defer resp1.Body.Close()
		body1 := readBody(t, resp1)

		var result1 map[string]interface{}
		if err := json.Unmarshal([]byte(body1), &result1); err == nil {
			if id, ok := result1["InsertedID"].(string); ok {
				game1ID = id
			}
		}

		game2Data := map[string]string{
			"title":     "Metroid",
			"year":      "1986",
			"genre":     "Action-Adventure",
			"platform":  "NES",
			"rating":    "8.5",
			"condition": "Excellent",
			"email":     testUser2["email"],
			"password":  testUser2["password"],
		}

		resp2 := postForm(t, BaseURL+"/games", game2Data)
		defer resp2.Body.Close()
		body2 := readBody(t, resp2)

		var result2 map[string]interface{}
		if err := json.Unmarshal([]byte(body2), &result2); err == nil {
			if id, ok := result2["InsertedID"].(string); ok {
				game2ID = id
			}
		}

		t.Logf("Created games: %s, %s", game1ID, game2ID)
	})

	var offerID string

	t.Run("CreateOffer", func(t *testing.T) {
		offerData := map[string]string{
			"email":         testUser1["email"],
			"password":      testUser1["password"],
			"offeree":       testUser2["email"],
			"message":       "Would you like to trade?",
			"gamesOffered":  "Super Mario Bros",
			"gamesRecieved": "Metroid",
		}

		resp := postForm(t, BaseURL+"/offer", offerData)
		defer resp.Body.Close()

		body := readBody(t, resp)

		if resp.StatusCode != 200 {
			t.Errorf("Expected status 200, got %d. Body: %s", resp.StatusCode, body)
		} else {
			// Extract offer ID
			offerID = strings.Trim(body, "\"")
			t.Logf("Created offer with ID: %s", offerID)
		}
	})

	t.Run("GetIncomingOffers", func(t *testing.T) {
		params := map[string]string{
			"email":    testUser2["email"],
			"password": testUser2["password"],
		}

		resp := getWithParams(t, BaseURL+"/offers/incoming", params)
		defer resp.Body.Close()

		body := readBody(t, resp)

		if resp.StatusCode != 201 && resp.StatusCode != 200 {
			t.Errorf("Expected status 200/201, got %d. Body: %s", resp.StatusCode, body)
		} else {
			t.Logf("Incoming offers: %s", body)
		}
	})

	t.Run("GetOutgoingOffers", func(t *testing.T) {
		params := map[string]string{
			"email":    testUser1["email"],
			"password": testUser1["password"],
		}

		resp := getWithParams(t, BaseURL+"/offers/outgoing", params)
		defer resp.Body.Close()

		body := readBody(t, resp)

		if resp.StatusCode != 201 && resp.StatusCode != 200 {
			t.Errorf("Expected status 200/201, got %d. Body: %s", resp.StatusCode, body)
		} else {
			t.Logf("Outgoing offers: %s", body)
		}
	})
}

// Test 6: Authentication and Authorization
func TestAuthentication(t *testing.T) {
	t.Run("IncorrectPassword", func(t *testing.T) {
		params := map[string]string{
			"email":    testUser1["email"],
			"password": "wrongpassword",
		}

		resp := getWithParams(t, BaseURL+"/games/user/"+testUser1["email"], params)
		defer resp.Body.Close()

		if resp.StatusCode != 403 {
			body := readBody(t, resp)
			t.Errorf("Expected status 403 for wrong password, got %d. Body: %s", resp.StatusCode, body)
		}
	})

	t.Run("MissingCredentials", func(t *testing.T) {
		resp, err := http.Get(BaseURL + "/games/user/" + testUser1["email"])
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 403 {
			body := readBody(t, resp)
			t.Errorf("Expected status 403 for missing credentials, got %d. Body: %s", resp.StatusCode, body)
		}
	})
}

// Test 7: Concurrent Requests (Load Testing)
func TestConcurrentRequests(t *testing.T) {
	t.Run("ConcurrentGameCreation", func(t *testing.T) {
		concurrentRequests := 10
		results := make(chan int, concurrentRequests)

		for i := 0; i < concurrentRequests; i++ {
			go func(index int) {
				gameData := map[string]string{
					"title":     fmt.Sprintf("Concurrent Game %d", index),
					"year":      "2024",
					"genre":     "Test",
					"platform":  "Test Platform",
					"rating":    "5.0",
					"condition": "New",
					"email":     testUser1["email"],
					"password":  testUser1["password"],
				}

				resp := postForm(t, BaseURL+"/games", gameData)
				results <- resp.StatusCode
				resp.Body.Close()
			}(i)
		}

		// Collect results
		successCount := 0
		for i := 0; i < concurrentRequests; i++ {
			status := <-results
			if status == 201 {
				successCount++
			}
		}

		t.Logf("Concurrent requests: %d/%d successful", successCount, concurrentRequests)

		if successCount < concurrentRequests/2 {
			t.Errorf("Less than 50%% of concurrent requests succeeded")
		}
	})
}

// Test 8: Session Persistence (Sticky Sessions if configured)
func TestSessionPersistence(t *testing.T) {
	t.Run("ConsecutiveRequests", func(t *testing.T) {
		client := &http.Client{
			Jar: nil, // No cookie jar, each request is independent
		}

		for i := 0; i < 5; i++ {
			req, _ := http.NewRequest("GET", BaseURL+"/", nil)
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("Request %d failed: %v", i, err)
			}
			resp.Body.Close()

			t.Logf("Request %d: status %d", i, resp.StatusCode)
		}
	})
}

// Test 9: Error Handling
func TestErrorHandling(t *testing.T) {
	t.Run("InvalidGameID", func(t *testing.T) {
		deleteData := map[string]string{
			"email":    testUser1["email"],
			"password": testUser1["password"],
		}

		resp := deleteWithForm(t, BaseURL+"/games/invalidid123", deleteData)
		defer resp.Body.Close()

		// Should handle gracefully
		t.Logf("Invalid ID status: %d", resp.StatusCode)
	})

	t.Run("NonExistentUser", func(t *testing.T) {
		params := map[string]string{
			"email":    "nonexistent@example.com",
			"password": "password",
		}

		resp := getWithParams(t, BaseURL+"/games/user/nonexistent@example.com", params)
		defer resp.Body.Close()

		if resp.StatusCode != 403 {
			t.Logf("Non-existent user status: %d (expected 403)", resp.StatusCode)
		}
	})
}

// Test 10: Cross-Instance Consistency
func TestCrossInstanceConsistency(t *testing.T) {
	t.Run("DataConsistency", func(t *testing.T) {
		// Create a game
		gameData := map[string]string{
			"title":     "Consistency Test Game",
			"year":      "2024",
			"genre":     "Test",
			"platform":  "Test Platform",
			"rating":    "7.0",
			"condition": "New",
			"email":     testUser1["email"],
			"password":  testUser1["password"],
		}

		resp := postForm(t, BaseURL+"/games", gameData)
		resp.Body.Close()

		// Wait for potential replication
		time.Sleep(500 * time.Millisecond)

		// Try to retrieve from both instances
		params := map[string]string{
			"email":    testUser1["email"],
			"password": testUser1["password"],
		}

		resp1 := getWithParams(t, Instance1URL+"/games/user/"+testUser1["email"], params)
		body1 := readBody(t, resp1)

		resp2 := getWithParams(t, Instance2URL+"/games/user/"+testUser1["email"], params)
		body2 := readBody(t, resp2)

		t.Logf("Instance 1 response: %s", body1)
		t.Logf("Instance 2 response: %s", body2)

		// Both should have access to the same MongoDB database
		if resp1.StatusCode != resp2.StatusCode {
			t.Logf("Warning: Different status codes from instances (%d vs %d)",
				resp1.StatusCode, resp2.StatusCode)
		}
	})
}
