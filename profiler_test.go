package main

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/pprof/profile"
	"webtyp.com/devbrowser/cdproto/profiler"
)

func TestWriteProfile(t *testing.T) {
	buf, err := os.ReadFile("testdata/wasm.prof")
	if err != nil {
		t.Fatal(err)
	}
	var outBuf bytes.Buffer

	cProf := profiler.Profile{}
	err = json.Unmarshal(buf, &cProf)
	if err != nil {
		t.Fatal(err)
	}
	fnMap := make(map[int]string)
	err = WriteProfile(&cProf, &outBuf, fnMap)
	if err != nil {
		t.Fatal(err)
	}

	golden, err := os.ReadFile("testdata/pprof.out")
	if err != nil {
		t.Fatal(err)
	}
	gotProf, err := profile.Parse(&outBuf)
	if err != nil {
		t.Fatalf("parse generated profile: %v", err)
	}
	wantProf, err := profile.Parse(bytes.NewReader(golden))
	if err != nil {
		t.Fatalf("parse golden profile: %v", err)
	}
	if gotProf.String() != wantProf.String() {
		t.Errorf("generated profile is not correct")
	}
}
