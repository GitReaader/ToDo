//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestCreateAndList(t *testing.T) {
	name := fmt.Sprintf("it-%d", time.Now().UnixNano())
	body := fmt.Sprintf(`{"name":"%s","description":"integration"}`, name)

	resp, err := http.Post("http://localhost:8080/create", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	listResp, err := http.Get("http://localhost:8080/list")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listResp.Body.Close() }()

	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want %d", listResp.StatusCode, http.StatusOK)
	}

	var tasks []struct{ Name string }
	if err := json.NewDecoder(listResp.Body).Decode(&tasks); err != nil {
		t.Fatal(err)
	}

	for _, task := range tasks {
		if task.Name == name {
			return
		}
	}
	t.Fatalf("task %q not found in list", name)
}
