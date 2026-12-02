package thingscloud

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestWriteAtAncestorTask7ProjectAreaMove(t *testing.T) {
	for _, expected := range []int{1, 2} {
		t.Run(strconv.Itoa(expected), func(t *testing.T) {
			project, area := EncodeUUID([16]byte{0x80, 1}), EncodeUUID([16]byte{0x80, 2})
			posts := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					fmt.Fprint(w, historyPage(2,
						taskHistoryBatch(project, ItemKindTask7, 0, `{"tp":1,"rr":null,"rp":null,"rt":[]}`),
						`{}`,
					))
					return
				}
				posts++
				if r.URL.Query().Get("ancestor-index") != "2" {
					t.Errorf("unexpected ancestor: %s", r.URL.RawQuery)
				}
				fmt.Fprint(w, `{"server-head-index":3}`)
			}))
			defer server.Close()
			h := New(server.URL, "sandbox@example.invalid", "synthetic").HistoryWithID("test-history")
			h.LatestServerIndex = expected
			err := h.WriteAtAncestor(expected, rawWriteProbe{
				id: project, body: task7UpdateBody(fmt.Sprintf(`"ar":[%q],"ix":-2077`, area)),
			})
			if expected == 1 {
				var conflict *HTTPError
				if !errors.As(err, &conflict) || conflict.StatusCode != http.StatusConflict ||
					posts != 0 || h.LatestServerIndex != expected {
					t.Fatalf("want conflict before POST with unchanged history; err=%v posts=%d latest=%d", err, posts, h.LatestServerIndex)
				}
				return
			}
			if err != nil || posts != 1 || h.LatestServerIndex != 3 {
				t.Fatalf("want exactly one commit; err=%v posts=%d latest=%d", err, posts, h.LatestServerIndex)
			}
		})
	}
}
