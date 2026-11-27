package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDecisionsSelection(t *testing.T) {
	prompt := Prompt{Description: "Wool socks", Path: []string{"Apparel"}, Options: []Option{
		{ID: "shoes", Name: "Shoes"}, {ID: "socks", FullName: "Apparel > Socks"},
	}}
	for _, tc := range []struct {
		answer, want, errorPart string
	}{
		{`"type":"choice","choice":"2"`, "socks", ""},
		{`"type":"choice","choice":"none_of_these"`, "none of these", ""},
		{`"type":"choice","choice":"3"`, "", "outside"},
		{`"type":"refusal"`, "", "did not return"},
	} {
		t.Run(tc.answer, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v1/decisions" || r.Header.Get("Authorization") != "Bearer fake-key" {
					t.Error("unexpected Decisions route or authentication")
				}
				var b struct {
					Model     string             `json:"model"`
					Input     string             `json:"input"`
					Questions []decisionQuestion `json:"questions"`
				}
				if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
					t.Error(err)
				}
				if b.Model != decisionsModel || b.Input != prompt.Description || len(b.Questions) != 1 {
					t.Errorf("unexpected request: %+v", b)
				} else {
					q := b.Questions[0]
					if q.Type != "choice" || q.Name != selectionToolName || !strings.Contains(q.Instructions, "Apparel") ||
						len(q.Choices) != 3 || q.Choices[1] != (decisionChoice{"2", "Apparel > Socks"}) ||
						q.Choices[2].Value != noneSelection {
						t.Errorf("unexpected question: %+v", q)
					}
				}
				fmt.Fprintf(w, `{"answers":[{"name":"%s",%s}],"usage":{"input_tokens":17,"output_tokens":0,"total_tokens":17}}`, selectionToolName, tc.answer)
			}))
			defer s.Close()
			m, err := NewDecisionsModel("fake-key", WithBaseURL(s.URL+"/v1/"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := m.ChooseOption(context.Background(), prompt)
			if tc.errorPart != "" {
				if err == nil || !strings.Contains(err.Error(), tc.errorPart) {
					t.Fatalf("got %v, want error containing %q", err, tc.errorPart)
				}
				return
			}
			if err != nil || got.Choice != tc.want || got.Usage != (Usage{17, 0, 17}) {
				t.Fatalf("got %+v, %v", got, err)
			}
			if tc.want == "socks" && (got.ChoiceIndex == nil || *got.ChoiceIndex != 1) {
				t.Fatalf("unexpected socks index: %v", got.ChoiceIndex)
			}
			if tc.want == "none of these" && got.ChoiceIndex != nil {
				t.Fatal("stop must not have an index")
			}
		})
	}
}

func TestDecisionsBoundedRetries(t *testing.T) {
	for _, tc := range []struct{ status, want int }{{429, 3}, {401, 1}} {
		hits := 0
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			w.WriteHeader(tc.status)
		}))
		m, err := NewDecisionsModel("fake-key", WithBaseURL(s.URL))
		if err != nil {
			s.Close()
			t.Fatal(err)
		}
		m.sleep = func(context.Context, time.Duration) error { return nil }
		_, err = m.ChooseOption(context.Background(), Prompt{Options: []Option{{Name: "Socks"}}})
		s.Close()
		if err == nil || hits != tc.want {
			t.Errorf("HTTP %d: got %d calls, %v; want %d calls and an error", tc.status, hits, err, tc.want)
		}
	}
}
