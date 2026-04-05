package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

var baseURL string

func TestMain(m *testing.M) {
	baseURL = os.Getenv("TEST_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	os.Exit(m.Run())
}

func getToken(t *testing.T, role string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"role": role})
	resp, err := http.Post(baseURL+"/dummyLogin", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("dummyLogin request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dummyLogin: expected 200, got %d", resp.StatusCode)
	}
	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	token, ok := result["token"]
	if !ok || token == "" {
		t.Fatal("dummyLogin: missing token in response")
	}
	return token
}

func doRequest(t *testing.T, method, path, token string, body any) *http.Response {
	t.Helper()
	var reqBody *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reqBody = bytes.NewReader(b)
	} else {
		reqBody = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, baseURL+path, reqBody)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	return resp
}

func decodeBody(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer resp.Body.Close()
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return result
}

// tests

func TestInfo(t *testing.T) {
	resp, err := http.Get(baseURL + "/_info")
	if err != nil {
		t.Fatalf("/_info request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestCreateRoomScheduleAndBooking(t *testing.T) {
	adminToken := getToken(t, "admin")
	userToken := getToken(t, "user")

	// 1. Create room
	resp := doRequest(t, http.MethodPost, "/rooms/create", adminToken, map[string]any{
		"name":        "E2E Test Room",
		"description": "created by e2e test",
		"capacity":    4,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create room: expected 201, got %d", resp.StatusCode)
	}
	roomData := decodeBody(t, resp)
	roomObj, _ := roomData["room"].(map[string]any)
	roomID, _ := roomObj["id"].(string)
	if roomID == "" {
		t.Fatal("create room: missing id in response")
	}

	// 2. Create schedule
	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	wd := int(tomorrow.Weekday())
	if wd == 0 {
		wd = 7
	}
	resp = doRequest(t, http.MethodPost, "/rooms/"+roomID+"/schedule/create", adminToken, map[string]any{
		"daysOfWeek": []int{wd},
		"startTime":  "09:00",
		"endTime":    "10:00",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create schedule: expected 201, got %d", resp.StatusCode)
	}
	schedData := decodeBody(t, resp)
	schedObj, _ := schedData["schedule"].(map[string]any)
	if schedObj["id"] == nil {
		t.Fatal("create schedule: missing id in response")
	}

	// 3. List available slots
	dateStr := tomorrow.Format("2006-01-02")
	resp = doRequest(t, http.MethodGet, fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, dateStr), userToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list slots: expected 200, got %d", resp.StatusCode)
	}
	slotsData := decodeBody(t, resp)
	slotsArr, _ := slotsData["slots"].([]any)
	if len(slotsArr) == 0 {
		t.Fatal("list slots: expected at least one slot")
	}
	firstSlot, _ := slotsArr[0].(map[string]any)
	slotID, _ := firstSlot["id"].(string)
	if slotID == "" {
		t.Fatal("list slots: missing slot id")
	}

	// 4. Create booking as user
	resp = doRequest(t, http.MethodPost, "/bookings/create", userToken, map[string]any{
		"slotId": slotID,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking: expected 201, got %d", resp.StatusCode)
	}
	bookingData := decodeBody(t, resp)
	bookingObj, _ := bookingData["booking"].(map[string]any)
	bookingID, _ := bookingObj["id"].(string)
	if bookingID == "" {
		t.Fatal("create booking: missing id in response")
	}
	if bookingObj["status"] != "active" {
		t.Errorf("expected status active, got %v", bookingObj["status"])
	}

	// 5. Booking the same slot again must return 409
	resp = doRequest(t, http.MethodPost, "/bookings/create", userToken, map[string]any{
		"slotId": slotID,
	})
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("duplicate booking: expected 409, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestCancelBooking(t *testing.T) {
	adminToken := getToken(t, "admin")
	userToken := getToken(t, "user")

	// Create room
	resp := doRequest(t, http.MethodPost, "/rooms/create", adminToken, map[string]any{
		"name": "Cancel Test Room",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create room: expected 201, got %d", resp.StatusCode)
	}
	roomData := decodeBody(t, resp)
	roomObj, _ := roomData["room"].(map[string]any)
	roomID, _ := roomObj["id"].(string)

	// Create schedule
	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	wd := int(tomorrow.Weekday())
	if wd == 0 {
		wd = 7
	}
	resp = doRequest(t, http.MethodPost, "/rooms/"+roomID+"/schedule/create", adminToken, map[string]any{
		"daysOfWeek": []int{wd},
		"startTime":  "14:00",
		"endTime":    "15:00",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create schedule: expected 201, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// List slots and pick one
	dateStr := tomorrow.Format("2006-01-02")
	resp = doRequest(t, http.MethodGet, fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, dateStr), userToken, nil)
	slotsData := decodeBody(t, resp)
	slotsArr, _ := slotsData["slots"].([]any)
	if len(slotsArr) == 0 {
		t.Fatal("no slots available")
	}
	firstSlot, _ := slotsArr[0].(map[string]any)
	slotID, _ := firstSlot["id"].(string)

	// Create booking
	resp = doRequest(t, http.MethodPost, "/bookings/create", userToken, map[string]any{
		"slotId": slotID,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking: expected 201, got %d", resp.StatusCode)
	}
	bookingData := decodeBody(t, resp)
	bookingObj, _ := bookingData["booking"].(map[string]any)
	bookingID, _ := bookingObj["id"].(string)

	// Cancel booking
	resp = doRequest(t, http.MethodPost, "/bookings/"+bookingID+"/cancel", userToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel booking: expected 200, got %d", resp.StatusCode)
	}
	cancelData := decodeBody(t, resp)
	cancelObj, _ := cancelData["booking"].(map[string]any)
	if cancelObj["status"] != "cancelled" {
		t.Errorf("expected status cancelled, got %v", cancelObj["status"])
	}

	// Cancel again — must be idempotent (200, not error)
	resp = doRequest(t, http.MethodPost, "/bookings/"+bookingID+"/cancel", userToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("idempotent cancel: expected 200, got %d", resp.StatusCode)
	}
	cancelData2 := decodeBody(t, resp)
	cancelObj2, _ := cancelData2["booking"].(map[string]any)
	if cancelObj2["status"] != "cancelled" {
		t.Errorf("idempotent cancel: expected status cancelled, got %v", cancelObj2["status"])
	}

	// Slot should now be available again
	resp = doRequest(t, http.MethodGet, fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, dateStr), userToken, nil)
	slotsData2 := decodeBody(t, resp)
	slotsArr2, _ := slotsData2["slots"].([]any)
	found := false
	for _, s := range slotsArr2 {
		sm, _ := s.(map[string]any)
		if sm["id"] == slotID {
			found = true
			break
		}
	}
	if !found {
		t.Error("cancelled slot should appear as available again")
	}
}
