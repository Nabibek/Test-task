package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestAddNumbers(t *testing.T) {
	values := []int{3, 2, 1}
	expected := [][]int{
		{3},
		{2, 3},
		{1, 2, 3},
	}

	for i, v := range values {
		body, _ := json.Marshal(map[string]int{"value": v})
		resp, err := http.Post("http://localhost:8080/numbers", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatal(err)
		}

		var result []int
		json.NewDecoder(resp.Body).Decode(&result)

		if len(result) != len(expected[i]) {
			t.Fatalf("expected %v, got %v", expected[i], result)
		}
	}
}
