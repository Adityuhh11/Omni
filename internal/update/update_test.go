package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, tc := range []struct {
		latest, current string
		want            bool
	}{
		{"0.3.0", "0.2.0", true},
		{"0.2.0", "0.2.0", false},
		{"0.2.0", "0.3.0", false},
		{"0.10.0", "0.9.0", true}, // numbers, not text
		{"1.0.0", "0.9.9", true},
		{"0.2.0", "0.2.0-rc1", true},            // a release beats its candidate
		{"0.2.0-rc1", "0.2.0", false},           // and not the other way round
		{"1.7.0-beta.2", "1.7.0-beta.1", true},  // the next beta is offered to a beta tester
		{"1.7.0-beta.1", "1.7.0-beta.2", false}, // and an older one is not
		{"1.7.0-beta.10", "1.7.0-beta.9", true}, // numbers, not text, after the dot too
		{"1.7.0-rc.1", "1.7.0-beta.3", true},    // a candidate after the betas
		{"1.7.0-beta.1", "1.7.0-beta.1", false},
		{"1.7.0-beta.1", "1.6.0", true}, // a beta of the next version beats the release before it
		{"1.7.0-beta.1.1", "1.7.0-beta.1", true},
		{"0.2.0", "2026.10.18-977d522", true},
		{"0.2.0", "dev", false},
		{"garbage", "0.2.0", false},
	} {
		if got := Newer(tc.latest, tc.current); got != tc.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func checker(t *testing.T, current string, handler http.HandlerFunc) *Checker {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := NewChecker(current, nil, nil)
	c.url = srv.URL
	return c
}

// betaChecker asks a server that lists releases, as GitHub's /releases does, newest first by date.
func betaChecker(t *testing.T, current, list string) *Checker {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/list" {
			t.Errorf("the beta channel asked %s, want the list of releases", r.URL.Path)
		}
		w.Write([]byte(list))
	}))
	t.Cleanup(srv.Close)
	c := NewChecker(current, func() bool { return true }, nil)
	c.url, c.listURL = srv.URL+"/latest", srv.URL+"/list"
	return c
}

func TestTheBetaChannelTakesTheHighestVersionBetaOrNotAndNeverADraft(t *testing.T) {
	for _, tc := range []struct {
		name, current, list, want string
		newer                     bool
	}{
		{"a beta beyond the last release", "1.6.0",
			`[{"tag_name":"v1.7.0-beta.2","prerelease":true},{"tag_name":"v1.7.0-beta.1","prerelease":true},{"tag_name":"v1.6.0"}]`, "1.7.0-beta.2", true},
		{"the release a beta led to", "1.7.0-beta.2",
			`[{"tag_name":"v1.7.0"},{"tag_name":"v1.7.0-beta.2","prerelease":true}]`, "1.7.0", true},
		{"a draft is never offered", "1.6.0",
			`[{"tag_name":"v1.8.0-beta.1","prerelease":true,"draft":true},{"tag_name":"v1.6.0"}]`, "1.6.0", false},
		{"order by version, not by date", "1.6.0",
			`[{"tag_name":"v1.6.1"},{"tag_name":"v1.7.0-beta.1","prerelease":true}]`, "1.7.0-beta.1", true},
		{"a tag that is not a version is skipped", "1.6.0",
			`[{"tag_name":"nightly"},{"tag_name":"v1.6.0"}]`, "1.6.0", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rel, newer, err := betaChecker(t, tc.current, tc.list).Check(context.Background())
			if err != nil || rel.Version != tc.want || newer != tc.newer {
				t.Errorf("got %q newer=%v err=%v, want %q newer=%v", rel.Version, newer, err, tc.want, tc.newer)
			}
		})
	}
}

func TestAnEmptyListOfReleasesIsAnError(t *testing.T) {
	if _, _, err := betaChecker(t, "1.6.0", `[]`).Check(context.Background()); err == nil {
		t.Fatal("no error for a list with no release")
	}
}

func TestTheStableChannelNeverAsksForTheList(t *testing.T) {
	c := checker(t, "1.6.0", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"tag_name":"v1.6.0"}`))
	})
	c.listURL = "http://127.0.0.1:1/never"
	if _, _, err := c.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCheckFindsANewerRelease(t *testing.T) {
	c := checker(t, "0.2.0", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("no User-Agent: GitHub would refuse the request")
		}
		w.Write([]byte(`{"tag_name":"v0.3.0","html_url":"https://github.com/Adityuhh11/Omni/releases/tag/v0.3.0"}`))
	})
	rel, newer, err := c.Check(context.Background())
	if err != nil || !newer || rel.Version != "0.3.0" {
		t.Fatalf("got %+v newer=%v err=%v", rel, newer, err)
	}
	if found, ok := c.Found(); !ok || found.Version != "0.3.0" {
		t.Fatalf("Found() = %+v, %v", found, ok)
	}
}

func TestCheckForgetsAnUpdateThatIsNoLongerNewer(t *testing.T) {
	tag := "v0.3.0"
	c := checker(t, "0.2.0", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"tag_name":"` + tag + `","html_url":"x"}`))
	})
	c.Check(context.Background())
	tag = "v0.2.0"
	if _, newer, _ := c.Check(context.Background()); newer {
		t.Fatal("0.2.0 reported newer than 0.2.0")
	}
	if _, ok := c.Found(); ok {
		t.Fatal("Found() kept an update the last check did not see")
	}
}

func TestCheckReportsWhyItFailed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
	}{{"no release yet", http.StatusNotFound}, {"rate limited", http.StatusForbidden}} {
		c := checker(t, "0.2.0", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status) })
		if _, _, err := c.Check(context.Background()); err == nil {
			t.Errorf("%s: no error", tc.name)
		}
	}
}

const goodSum = "6f87d2b84cc83e6ecc88dc825250b6501f0a77774de585e6b6a198aca3a6ed5d"
