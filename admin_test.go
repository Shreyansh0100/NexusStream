package main

import "testing"

func TestAuth(t *testing.T) {
	t.Setenv("NS_TOKEN", "abc")
	h := func(q Request) Reply {
		if q.Token != "" {
			t.Fatal("token persisted")
		}
		return Reply{}
	}
	if authorized(Request{}, h).Error == "" || authorized(Request{Token: "abc"}, h).Error != "" {
		t.Fatal("auth")
	}
}
