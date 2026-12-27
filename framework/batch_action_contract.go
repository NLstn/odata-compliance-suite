package framework

import (
	"encoding/json"
	"fmt"
	"strings"
)

func BatchActionContractTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Transactional batch actions ("+version+")", "A registered transactional action and entity mutations commit or roll back together.", spec)
	formats := []string{"multipart"}
	if version != "4.0" {
		formats = append(formats, "json")
	}
	for _, format := range formats {
		for _, rollback := range []bool{false, true} {
			mode := "commit"
			if rollback {
				mode = "rollback"
			}
			suite.AddTestWithCapabilities(format+"_"+mode, "Transactional action "+format+" "+mode, []RequiredCapability{Require(CapBatch, ""), Require(CapInsert, "Products"), Require(CapUpdate, "Products"), Require(CapDelete, "Products")}, func(ctx *TestContext) error {
				max := Header{Key: "OData-MaxVersion", Value: version}
				created, err := ctx.POST("/Products", map[string]interface{}{"Name": "Batch Action Fixture", "Price": 100.0, "Status": 1}, max)
				if err != nil {
					return err
				}
				if err = ctx.AssertStatusCode(created, 201); err != nil {
					return err
				}
				var product struct{ ID string }
				if err = ctx.GetJSON(created, &product); err != nil {
					return err
				}
				if product.ID == "" {
					return fmt.Errorf("missing fixture identity")
				}
				path := "/Products(" + product.ID + ")"
				defer func() { _, _ = ctx.DELETE(path, max, Header{Key: "If-Match", Value: "*"}) }()
				read := func(wantPrice float64, wantName string) error {
					r, e := ctx.GET(path, max)
					if e != nil {
						return e
					}
					if e = ctx.AssertStatusCode(r, 200); e != nil {
						return e
					}
					var body map[string]interface{}
					if e = ctx.GetJSON(r, &body); e != nil {
						return e
					}
					if body["Price"] != wantPrice || body["Name"] != wantName {
						return fmt.Errorf("persisted data was %+v, want price %g and name %q", body, wantPrice, wantName)
					}
					return nil
				}
				control, err := ctx.POST(path+"/ApplyDiscount", map[string]interface{}{"percentage": 10}, max)
				if err != nil {
					return err
				}
				if err = ctx.AssertStatusCode(control, 200); err != nil {
					return err
				}
				if err = read(90, "Batch Action Fixture"); err != nil {
					return err
				}
				secondMethod, secondPath, secondBody := "PATCH", path, `{"Name":"Batch Action Changed"}`
				if rollback {
					secondMethod = "DELETE"
					secondPath = "/Products(00000000-0000-0000-0000-000000000000)"
					secondBody = ""
				}
				var resp *HTTPResponse
				if format == "multipart" {
					body := strings.Join([]string{"--batch_a", "Content-Type: multipart/mixed; boundary=group_a", "", "--group_a", "Content-Type: application/http", "Content-Transfer-Encoding: binary", "Content-ID: 1", "", "POST " + path + "/ApplyDiscount HTTP/1.1", "Content-Type: application/json", "", `{"percentage":50}`, "--group_a", "Content-Type: application/http", "Content-Transfer-Encoding: binary", "Content-ID: 2", "", secondMethod + " " + secondPath + " HTTP/1.1", "Content-Type: application/json", "", secondBody, "--group_a--", "--batch_a--", ""}, "\r\n")
					resp, err = ctx.POSTRaw("/$batch", []byte(body), "multipart/mixed; boundary=batch_a", max)
					if err != nil {
						return err
					}
					if err = ctx.AssertStatusCode(resp, 200); err != nil {
						return err
					}
					if rollback {
						if !strings.Contains(string(resp.Body), "HTTP/1.1 404") {
							return fmt.Errorf("second operation did not fail as expected: %s", resp.Body)
						}
					} else {
						if !strings.Contains(string(resp.Body), "HTTP/1.1 200") || !strings.Contains(string(resp.Body), "HTTP/1.1 204") {
							return fmt.Errorf("changeset did not report both successes: %s", resp.Body)
						}
					}
				} else {
					requests := []map[string]interface{}{
						{"id": "1", "atomicityGroup": "g", "method": "POST", "url": strings.TrimPrefix(path, "/") + "/ApplyDiscount", "headers": map[string]string{"Content-Type": "application/json"}, "body": map[string]interface{}{"percentage": 50}},
						{"id": "2", "atomicityGroup": "g", "method": secondMethod, "url": strings.TrimPrefix(secondPath, "/"), "headers": map[string]string{"Content-Type": "application/json"}},
					}
					if !rollback {
						requests[1]["body"] = json.RawMessage(secondBody)
					}
					resp, err = ctx.POST("/$batch", map[string]interface{}{"requests": requests}, max)
					if err != nil {
						return err
					}
					if err = ctx.AssertStatusCode(resp, 200); err != nil {
						return err
					}
					var result struct {
						Responses []struct {
							ID     string
							Status int
						}
					}
					if err = ctx.GetJSON(resp, &result); err != nil {
						return err
					}
					statuses := map[string]int{}
					for _, r := range result.Responses {
						statuses[r.ID] = r.Status
					}
					if rollback {
						if statuses["2"] != 404 {
							return fmt.Errorf("second operation status: %v", statuses)
						}
					} else if statuses["1"] != 200 || statuses["2"] != 204 {
						return fmt.Errorf("changeset statuses: %v", statuses)
					}
				}
				if rollback {
					return read(90, "Batch Action Fixture")
				}
				return read(45, "Batch Action Changed")
			})
		}
	}
	return suite
}
