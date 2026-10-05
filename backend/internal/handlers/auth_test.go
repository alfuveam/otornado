package handlers

import "testing"

func TestAllowedGoogleAudience(t *testing.T) {
	t.Setenv("GOOGLE_CLIENT_ID", "web.apps.googleusercontent.com")
	t.Setenv("GOOGLE_IOS_CLIENT_ID", "ios.apps.googleusercontent.com")
	cases := map[string]bool{
		"web.apps.googleusercontent.com":   true,
		"ios.apps.googleusercontent.com":   true,
		"outro.apps.googleusercontent.com": false,
		"":                                 false,
	}
	for aud, want := range cases {
		if got := allowedGoogleAudience(aud); got != want {
			t.Errorf("allowedGoogleAudience(%q) = %v, quer %v", aud, got, want)
		}
	}

	t.Setenv("GOOGLE_CLIENT_ID", "")
	t.Setenv("GOOGLE_IOS_CLIENT_ID", "")
	if allowedGoogleAudience("") {
		t.Error("sem Client IDs nada pode passar, nem aud vazio")
	}
}
