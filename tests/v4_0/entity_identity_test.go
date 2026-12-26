package v4_0

import (
	"net/url"
	"testing"
)

func TestEntityIdentityURI(t *testing.T) {
	base, _ := url.Parse("https://example.test/odata/Products?$top=2")
	for _, tc := range []struct {
		id, context, want string
	}{
		{"Products(abc)", "$metadata#Products", "https://example.test/odata/Products(abc)"},
		{"https://EXAMPLE.test/odata/Products(%61bc)", "", "https://example.test/odata/Products(abc)"},
		{"urn:example:a%2fb", "", "urn:example:a%2Fb"},
		{"a b", "", ""},
		{"é", "", ""},
		{"Products(%zz)", "", ""},
		{"urn:example:x?foo=%ZZ", "", ""},
		{"", "", ""},
	} {
		got, err := entityIdentity(base, map[string]interface{}{"@odata.id": tc.id, "@odata.context": tc.context})
		if tc.want == "" {
			if err == nil {
				t.Errorf("expected invalid URI for %q, got %q", tc.id, got)
			}
		} else if err != nil || got != tc.want {
			t.Errorf("%q: got %q (%v), want %q", tc.id, got, err, tc.want)
		}
	}
}
