package v4_0

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// EntityIdentity covers the entity-id invariants of Protocol §4.1 (and the
// relative-reference rules of JSON Format §4.3 and §4.5.7).
func EntityIdentity() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"4.1 Entity identity",
		"Checks stable, distinct URI identifiers across collection, entity and reference representations.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752205",
	)
	suite.AddTest("test_entity_id_stable_and_distinct", "Two fixture products have distinct IDs, invariant across list, read and $ref", func(ctx *framework.TestContext) error {
		full := framework.Header{Key: "Accept", Value: "application/json;odata.metadata=full"}
		listPath := "/Products?$top=2&$select=ID"
		resp, err := ctx.GET(listPath, full)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		var list struct {
			Context string                   `json:"@odata.context"`
			Value   []map[string]interface{} `json:"value"`
		}
		if err := ctx.GetJSON(resp, &list); err != nil {
			return err
		}
		if len(list.Value) != 2 {
			return fmt.Errorf("reference fixture must return two products; got %d", len(list.Value))
		}
		base, err := url.Parse(ctx.ServerURL() + listPath)
		if err != nil {
			return err
		}
		base, err = identityBase(base, list.Context)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, product := range list.Value {
			key, err := parseEntityID(product["ID"])
			if err != nil {
				return err
			}
			listID, err := entityIdentity(base, product)
			if err != nil {
				return err
			}
			if seen[listID] {
				return fmt.Errorf("distinct fixture products returned the same entity-id %q", listID)
			}
			seen[listID] = true
			// Only request known fixture resources, not arbitrary URLs from payloads.
			entityPath := fmt.Sprintf("/Products(%s)", key)
			for _, path := range []string{entityPath, entityPath + "/$ref"} {
				other, err := ctx.GET(path, full)
				if err != nil {
					return err
				}
				if err := ctx.AssertStatusCode(other, 200); err != nil {
					return err
				}
				var payload map[string]interface{}
				if err := ctx.GetJSON(other, &payload); err != nil {
					return err
				}
				if path == entityPath {
					gotKey, err := parseEntityID(payload["ID"])
					if err != nil || gotKey != key {
						return fmt.Errorf("GET returned the wrong fixture key: got %q (%v), want %q", gotKey, err, key)
					}
				}
				otherBase, err := url.Parse(ctx.ServerURL() + path)
				if err != nil {
					return err
				}
				otherID, err := entityIdentity(otherBase, payload)
				if err != nil {
					return err
				}
				if listID != otherID {
					return fmt.Errorf("entity-id changed for fixture product %s at %s: %q != %q", key, path, listID, otherID)
				}
			}
		}
		return nil
	})
	return suite
}

func identityBase(base *url.URL, context string) (*url.URL, error) {
	if context == "" {
		return base, nil
	}
	u, err := url.Parse(context)
	if err != nil {
		return nil, fmt.Errorf("invalid context URI: %w", err)
	}
	return base.ResolveReference(u), nil
}

func entityIdentity(base *url.URL, payload map[string]interface{}) (string, error) {
	context, _ := payload["@odata.context"].(string)
	base, err := identityBase(base, context)
	if err != nil {
		return "", err
	}
	id, ok := payload["@odata.id"].(string)
	if !ok || id == "" {
		return "", fmt.Errorf("persisted entity must have a nonempty string @odata.id in full metadata")
	}
	// The protocol requires URIs (rather than unencoded IRIs) in 4.0.
	for _, c := range id {
		if !strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~:/?#[]@!$&'()*+,;=%", c) {
			return "", fmt.Errorf("entity-id contains a character not allowed in a URI: %q", id)
		}
	}
	// url.Parse doesn't validate percent escapes in every URL component.
	for i := 0; i < len(id); i++ {
		if id[i] == '%' {
			if i+2 >= len(id) || !isHex(id[i+1]) || !isHex(id[i+2]) {
				return "", fmt.Errorf("invalid percent escape in entity-id %q", id)
			}
			i += 2
		}
	}
	u, err := url.Parse(id)
	if err != nil {
		return "", fmt.Errorf("invalid entity-id URI reference: %w", err)
	}
	resolved := base.ResolveReference(u)
	resolved.Scheme = strings.ToLower(resolved.Scheme)
	resolved.Host = strings.ToLower(resolved.Host)
	return normalizeIdentityEscapes(resolved.String()), nil
}

func isHex(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
}

// Percent-encoded unreserved characters are equivalent to their literal
// spelling; reserved characters are not. Normalize hex case without decoding
// a percent-encoded delimiter into a different URI.
func normalizeIdentityEscapes(s string) string {
	var result strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			escape := s[i : i+3]
			decoded, _ := url.PathUnescape(escape)
			if strings.Contains("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~", decoded) {
				result.WriteString(decoded)
			} else {
				result.WriteString(strings.ToUpper(escape))
			}
			i += 2
		} else {
			result.WriteByte(s[i])
		}
	}
	return result.String()
}
