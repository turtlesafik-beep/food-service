package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminAuthProtectsOrderExport(t *testing.T) {
	t.Setenv("ADMIN_USER", "admin")
	t.Setenv("ADMIN_PASSWORD", "secret")

	called := false
	protected := adminAuth(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	cases := []struct {
		name     string
		user     string
		password string
		withAuth bool
		want     int
	}{
		{name: "no credentials", want: http.StatusUnauthorized},
		{name: "wrong password", user: "admin", password: "wrong", withAuth: true, want: http.StatusUnauthorized},
		{name: "wrong user", user: "other", password: "secret", withAuth: true, want: http.StatusUnauthorized},
		{name: "valid credentials", user: "admin", password: "secret", withAuth: true, want: http.StatusOK},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			called = false

			request := httptest.NewRequest(
				http.MethodGet,
				"/api/admin/orders/export?start_date=2026-11-01&end_date=2026-11-30",
				nil,
			)
			if testCase.withAuth {
				request.SetBasicAuth(testCase.user, testCase.password)
			}

			recorder := httptest.NewRecorder()
			protected(recorder, request)

			if recorder.Code != testCase.want {
				t.Fatalf("status = %d, want %d", recorder.Code, testCase.want)
			}

			wantCalled := testCase.want == http.StatusOK
			if called != wantCalled {
				t.Fatalf("export handler called = %v, want %v", called, wantCalled)
			}

			if testCase.want == http.StatusUnauthorized {
				if got := recorder.Header().Get("WWW-Authenticate"); got == "" {
					t.Fatal("unauthorized response has no WWW-Authenticate header")
				}
			}
		})
	}
}
