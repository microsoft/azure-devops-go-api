package azuredevops

import "testing"

func TestTransformRouteTemplateEscapesCompositeTokens(t *testing.T) {
	got := transformRouteTemplate(
		"_apis/packaging/feeds/{feedId}/npm/@{packageScope}/{unscopedPackageName}/versions/{packageVersion}",
		map[string]string{
			"feedId":              "my-feed",
			"packageScope":        "myscope/extra?q=1#frag",
			"unscopedPackageName": "pkg",
			"packageVersion":      "1.0.0",
		},
	)
	want := "/_apis/packaging/feeds/my-feed/npm/@myscope%2Fextra%3Fq=1%23frag/pkg/versions/1.0.0"
	if got != want {
		t.Fatalf("unexpected route: got %q, want %q", got, want)
	}
}

func TestTransformRouteTemplateRejectsDotSegments(t *testing.T) {
	for _, bad := range []string{".", ".."} {
		if got := transformRouteTemplate("{project}/_apis/git/repositories/{repositoryId}", map[string]string{
			"project":      "proj",
			"repositoryId": bad,
		}); got != "" {
			t.Fatalf("expected empty route for %q, got %q", bad, got)
		}
		if got := transformRouteTemplate("_apis/packaging/feeds/{feedId}/npm/@{packageScope}", map[string]string{
			"feedId":       "feed",
			"packageScope": bad,
		}); got != "" {
			t.Fatalf("expected empty route for composite %q, got %q", bad, got)
		}
	}
}
