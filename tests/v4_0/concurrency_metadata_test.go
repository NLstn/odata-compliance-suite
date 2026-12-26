package v4_0

import (
	"fmt"
	"testing"
)

func TestConcurrencyDeclaredOnEntitySet(t *testing.T) {
	for _, tc := range []struct {
		name, inline, external string
		want                   bool
	}{
		{"inline empty collection", `<Annotation Term="C.OptimisticConcurrency"><Collection/></Annotation>`, "", true},
		{"out of line alias", "", `<Annotations Target="M.Container/Products"><Annotation Term="Org.OData.Core.V1.OptimisticConcurrency"><Collection/></Annotation></Annotations>`, true},
		{"wrong entity type target", "", `<Annotations Target="Model.Product"><Annotation Term="C.OptimisticConcurrency"><Collection/></Annotation></Annotations>`, false},
		{"absent", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`<Edmx><Reference><Include Namespace="Org.OData.Core.V1" Alias="C"/></Reference><DataServices><Schema Namespace="Model" Alias="M"><EntityContainer Name="Container"><EntitySet Name="Products" EntityType="Model.Product">%s</EntitySet></EntityContainer>%s</Schema></DataServices></Edmx>`, tc.inline, tc.external)
			got, err := concurrencyDeclaredInMetadata([]byte(body), "Products")
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
