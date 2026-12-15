package gitprovider_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	gp "github.com/Paca-AI/plugin-sdk-go/gitprovider"
	"github.com/Paca-AI/plugin-sdk-go/gitprovider/fakeprovider"
)

func TestListReviewsContract(t *testing.T) {
	if !gp.Implemented(fakeprovider.New()).ReviewList || gp.Implemented(fakeprovider.NewMinimal()).ReviewList {
		t.Fatal("ReviewList implementation detection is wrong")
	}
	found := false
	for _, op := range gp.Operations() {
		if op.Name == "list_reviews" && op.Capability == "review_list" {
			found = true
		}
	}
	if !found {
		t.Fatal("list_reviews must be gated by review_list")
	}
	for name, typ := range map[string]reflect.Type{"Review": reflect.TypeOf(gp.Review{}), "ReviewPage": reflect.TypeOf(gp.ReviewPage{})} {
		if gp.WireTypes()[name] != typ {
			t.Errorf("WireTypes missing %s", name)
		}
	}
	for _, tc := range []struct {
		value any
		want  string
	}{
		{gp.ReviewPage{Items: []gp.Review{}}, `{"items":[]}`},
		{gp.ReviewPage{Items: []gp.Review{{ID: "r1", Author: "bot", AuthorKind: gp.ActorBot, State: "commented", Body: "see body", CommitSHA: "abc"}}},
			`{"items":[{"id":"r1","author":"bot","author_kind":"bot","state":"commented","body":"see body","commit_sha":"abc"}]}`},
	} {
		got, err := json.Marshal(tc.value)
		if err != nil || string(got) != tc.want {
			t.Errorf("marshal: %s, %v; want %s", got, err, tc.want)
		}
	}
}

func TestListReviewsFakeReturnsSeededReview(t *testing.T) {
	target := gp.Target{Identity: gp.IdentityRef{ID: fakeprovider.IdentityID}, Repo: gp.RepoRef{FullPath: fakeprovider.RepoPath}}
	page, err := fakeprovider.New().ListReviews(context.Background(), gp.PagedCRRequest{Target: target, Number: fakeprovider.SeedCRNumber})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Body == "" || page.Items[0].CommitSHA != fakeprovider.SeedHeadSHA {
		t.Fatalf("seeded review missing body or commit SHA: %+v", page.Items)
	}
	if _, err := fakeprovider.New().ListReviews(context.Background(), gp.PagedCRRequest{Target: target, Number: "404"}); err == nil {
		t.Fatal("unknown change request must error")
	}
}

type missingReviewLister struct{ gp.Provider }

func (p missingReviewLister) Describe() gp.Info {
	i := p.Provider.Describe()
	i.Capabilities.ReviewList = true
	return i
}

type hiddenReviewLister struct{ *fakeprovider.Full }

func (p hiddenReviewLister) Describe() gp.Info {
	i := p.Full.Describe()
	i.Capabilities.ReviewList = false
	return i
}

func TestListReviewsWireGuards(t *testing.T) {
	for _, p := range []gp.Provider{fakeprovider.NewMinimal(), missingReviewLister{fakeprovider.NewMinimal()}, hiddenReviewLister{fakeprovider.New()}} {
		status, raw := gp.Dispatch(context.Background(), p, "list_reviews", []byte(`{}`))
		var env gp.Envelope
		if err := json.Unmarshal(raw, &env); err != nil || status != 501 || env.Error == nil || !errors.Is(env.Error, gp.ErrUnsupported) {
			t.Errorf("unsupported: status=%d body=%s err=%v", status, raw, err)
		}
	}
	for _, body := range [][]byte{nil, []byte(`{`)} {
		status, raw := gp.Dispatch(context.Background(), fakeprovider.New(), "list_reviews", body)
		var env gp.Envelope
		if err := json.Unmarshal(raw, &env); err != nil || status != 400 || env.Error == nil || env.Error.Code != gp.CodeValidation {
			t.Errorf("invalid body: status=%d body=%s err=%v", status, raw, err)
		}
	}
}
