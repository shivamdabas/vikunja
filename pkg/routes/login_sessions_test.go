package routes_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/routes"
	"code.vikunja.io/api/pkg/user"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func setupTestDB(t *testing.T) {
	x, err := db.CreateTestEngine()
	if err != nil {
		t.Fatalf("Failed to create test engine: %v", err)
	}

	tables := []interface{}{}
	tables = append(tables, models.GetTables()...)
	tables = append(tables, user.GetTables()...)
	err = x.Sync2(tables...)
	if err != nil {
		t.Fatalf("Failed to sync tables: %v", err)
	}

	// Clear existing data
	session := db.NewSession()
	defer session.Close()
	
	_, err = session.Exec("DELETE FROM login_sessions")
	if err != nil {
		t.Logf("Warning: could not clear login_sessions: %v", err)
	}
	_, err = session.Exec("DELETE FROM team_members")
	if err != nil {
		t.Logf("Warning: could not clear team_members: %v", err)
	}
	_, err = session.Exec("DELETE FROM teams")
	if err != nil {
		t.Logf("Warning: could not clear teams: %v", err)
	}
	_, err = session.Exec("DELETE FROM users")
	if err != nil {
		t.Logf("Warning: could not clear users: %v", err)
	}

	// Create test user
	testUser := &user.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}
	_, err = session.Insert(testUser)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Create login session
	loginSession := &models.LoginSession{
		ID:        1,
		UserID:    1,
		Timestamp: time.Now(),
		IP:        "127.0.0.1",
	}
	_, err = session.Insert(loginSession)
	if err != nil {
		t.Fatalf("Failed to create login session: %v", err)
	}

	err = session.Commit()
	if err != nil {
		t.Fatalf("Failed to commit: %v", err)
	}
}

func createAuthContext(userID int64) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["type"] = 1.0 // AuthTypeUser as float64
	claims["id"] = float64(userID) // JWT numbers are float64
	claims["exp"] = float64(time.Now().Add(time.Hour).Unix())
	claims["email"] = "test@example.com"
	claims["username"] = "testuser"
	claims["name"] = "Test User"

	c.Set("user", token)
	return c, rec
}

func TestGetUserLoginSessions_WithAuth(t *testing.T) {
	setupTestDB(t)

	c, rec := createAuthContext(1)
	c.SetParamNames("userId")
	c.SetParamValues("1")

	err := routes.GetUserLoginSessions(c)
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d. Body: %s", rec.Code, rec.Body.String())
	}
}

func TestGetUserLoginSessions_NoAuth(t *testing.T) {
	setupTestDB(t)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("userId")
	c.SetParamValues("1")

	err := routes.GetUserLoginSessions(c)
	if err == nil {
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401, got %d", rec.Code)
		}
	} else {
		if he, ok := err.(*echo.HTTPError); ok {
			if he.Code != http.StatusUnauthorized {
				t.Errorf("Expected 401, got %d", he.Code)
			}
		}
	}
}

// Comprehensive test cases for user login sessions
func TestGetUserLoginSessions_Success_OwnSessions(t *testing.T) {
	setupTestDB(t)

	c, rec := createAuthContext(1)
	c.SetParamNames("userId")
	c.SetParamValues("1")

	err := routes.GetUserLoginSessions(c)
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var sessions []models.LoginSession
	if err := json.NewDecoder(rec.Body).Decode(&sessions); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Should return 1 session for user 1
	if len(sessions) != 1 {
		t.Fatalf("Expected 1 session, got %d", len(sessions))
	}

	// Verify the session belongs to the correct user
	if sessions[0].UserID != 1 {
		t.Fatalf("Expected session for user 1, got user %d", sessions[0].UserID)
	}
}

func TestGetUserLoginSessions_Success_AdminAccessOtherUser(t *testing.T) {
	setupTestDB(t)

	// Setup test data with team and members
	session := db.NewSession()
	defer session.Close()

	// Create admin user
	adminUser := &user.User{
		ID:       2,
		Username: "admin",
		Email:    "admin@example.com",
	}
	_, err := session.Insert(adminUser)
	if err != nil {
		t.Fatalf("Failed to create admin user: %v", err)
	}

	// Create team
	team := &models.Team{
		ID:          1,
		Name:        "Test Team",
		Description: "Test team description",
		CreatedByID: 2,
	}
	_, err = session.Insert(team)
	if err != nil {
		t.Fatalf("Failed to create team: %v", err)
	}

	// Add admin user as team admin
	adminMember := &models.TeamMember{
		TeamID: 1,
		UserID: 2,
		Admin:  true,
	}
	_, err = session.Insert(adminMember)
	if err != nil {
		t.Fatalf("Failed to create admin team member: %v", err)
	}

	// Add regular user as team member  
	regularMember := &models.TeamMember{
		TeamID: 1,
		UserID: 1,
		Admin:  false,
	}
	_, err = session.Insert(regularMember)
	if err != nil {
		t.Fatalf("Failed to create regular team member: %v", err)
	}

	err = session.Commit()
	if err != nil {
		t.Fatalf("Failed to commit: %v", err)
	}

	// Admin user (ID: 2) accessing regular user's (ID: 1) login sessions
	c, rec := createAuthContextWithUser(2, "admin", "admin@example.com")
	c.SetParamNames("userId")
	c.SetParamValues("1") // Regular user's ID

	err = routes.GetUserLoginSessions(c)
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var sessions []models.LoginSession
	if err := json.NewDecoder(rec.Body).Decode(&sessions); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Should return 1 session for user 1
	if len(sessions) != 1 {
		t.Fatalf("Expected 1 session, got %d", len(sessions))
	}

	// Verify the session belongs to user 1
	if sessions[0].UserID != 1 {
		t.Fatalf("Expected session for user 1, got user %d", sessions[0].UserID)
	}
}

func TestGetUserLoginSessions_Forbidden_AccessOtherUser(t *testing.T) {
	setupTestDB(t)

	// Create another user for testing
	session := db.NewSession()
	defer session.Close()

	otherUser := &user.User{
		ID:       2,
		Username: "otheruser",
		Email:    "other@example.com",
	}
	_, err := session.Insert(otherUser)
	if err != nil {
		t.Fatalf("Failed to create other user: %v", err)
	}

	err = session.Commit()
	if err != nil {
		t.Fatalf("Failed to commit: %v", err)
	}

	// User 1 trying to access user 2's sessions (no team relationship)
	c, rec := createAuthContext(1)
	c.SetParamNames("userId") 
	c.SetParamValues("2") // Different user

	err = routes.GetUserLoginSessions(c)
	if err == nil {
		if rec.Code != http.StatusForbidden {
			t.Fatalf("Expected 403 Forbidden, got %d", rec.Code)
		}
	} else {
		if he, ok := err.(*echo.HTTPError); ok {
			if he.Code != http.StatusForbidden {
				t.Fatalf("Expected HTTP 403 Forbidden, got %d", he.Code)
			}
		} else {
			t.Fatalf("Expected HTTP error, got: %v", err)
		}
	}
}

// Team login session tests with proper admin/non-admin scenarios
func TestGetTeamLoginSessions_Success_AdminUser(t *testing.T) {
	setupTestDB(t)

	// Setup test data with team and members
	session := db.NewSession()
	defer session.Close()

	// Create admin user
	adminUser := &user.User{
		ID:       2,
		Username: "admin",
		Email:    "admin@example.com",
	}
	_, err := session.Insert(adminUser)
	if err != nil {
		t.Fatalf("Failed to create admin user: %v", err)
	}

	// Create team
	team := &models.Team{
		ID:          1,
		Name:        "Test Team",
		Description: "Test team description",
		CreatedByID: 2,
	}
	_, err = session.Insert(team)
	if err != nil {
		t.Fatalf("Failed to create team: %v", err)
	}

	// Add admin user as team admin
	adminMember := &models.TeamMember{
		TeamID: 1,
		UserID: 2,
		Admin:  true,
	}
	_, err = session.Insert(adminMember)
	if err != nil {
		t.Fatalf("Failed to create admin team member: %v", err)
	}

	// Add regular user as team member  
	regularMember := &models.TeamMember{
		TeamID: 1,
		UserID: 1,
		Admin:  false,
	}
	_, err = session.Insert(regularMember)
	if err != nil {
		t.Fatalf("Failed to create regular team member: %v", err)
	}

	// Create login session for admin user
	adminSession := &models.LoginSession{
		ID:        2,
		UserID:    2,
		Timestamp: time.Now().Add(-time.Hour),
		IP:        "192.168.1.2",
	}
	_, err = session.Insert(adminSession)
	if err != nil {
		t.Fatalf("Failed to create admin login session: %v", err)
	}

	err = session.Commit()
	if err != nil {
		t.Fatalf("Failed to commit: %v", err)
	}

	// Admin user accessing team login sessions
	c, rec := createAuthContextWithUser(2, "admin", "admin@example.com")
	c.SetParamNames("teamId")
	c.SetParamValues("1")

	err = routes.GetTeamLoginSessions(c)
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var sessions []models.LoginSession
	if err := json.NewDecoder(rec.Body).Decode(&sessions); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Should return sessions for both team members (users 1 and 2)
	if len(sessions) != 2 {
		t.Fatalf("Expected 2 sessions, got %d", len(sessions))
	}

	// Verify sessions belong to team members
	userIds := make(map[int64]bool)
	for _, session := range sessions {
		userIds[session.UserID] = true
	}

	if !userIds[1] || !userIds[2] {
		t.Fatalf("Expected sessions for users 1 and 2, got sessions for users: %v", userIds)
	}
}

func TestGetTeamLoginSessions_Forbidden_NonAdminUser(t *testing.T) {
	setupTestDB(t)

	// Setup test data
	session := db.NewSession()
	defer session.Close()

	// Create team
	team := &models.Team{
		ID:          1,
		Name:        "Test Team",
		Description: "Test team description",
		CreatedByID: 1,
	}
	_, err := session.Insert(team)
	if err != nil {
		t.Fatalf("Failed to create team: %v", err)
	}

	// Add regular user as non-admin team member
	regularMember := &models.TeamMember{
		TeamID: 1,
		UserID: 1,
		Admin:  false, // Not an admin
	}
	_, err = session.Insert(regularMember)
	if err != nil {
		t.Fatalf("Failed to create regular team member: %v", err)
	}

	err = session.Commit()
	if err != nil {
		t.Fatalf("Failed to commit: %v", err)
	}

	// Regular user trying to access team login sessions
	c, rec := createAuthContext(1)
	c.SetParamNames("teamId")
	c.SetParamValues("1")

	err = routes.GetTeamLoginSessions(c)
	if err == nil {
		if rec.Code != http.StatusForbidden {
			t.Fatalf("Expected 403 Forbidden, got %d", rec.Code)
		}
	} else {
		if he, ok := err.(*echo.HTTPError); ok {
			if he.Code != http.StatusForbidden {
				t.Fatalf("Expected HTTP 403 Forbidden, got %d", he.Code)
			}
		} else {
			t.Fatalf("Expected HTTP error, got: %v", err)
		}
	}
}

func createAuthContextWithUser(userID int64, username, email string) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["type"] = 1.0 // AuthTypeUser as float64
	claims["id"] = float64(userID) // JWT numbers are float64
	claims["exp"] = float64(time.Now().Add(time.Hour).Unix())
	claims["email"] = email
	claims["username"] = username
	claims["name"] = username

	c.Set("user", token)
	return c, rec
}
