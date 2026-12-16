package main

import (
	"encoding/json"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testModulus = "a3f57bc392e6edc392b9ec9f3d79337b339ab4626e265de042e2139235e5f4f21397be9176d98c60824cb3a344d989904b15" +
		"15bdb263ed3a6f2529cd61d819620bc7b6c6478f49b742c3f19ecada32d32b48717418cb61555e460746acf4c5658cf92d0b" +
		"e376ba296bfbd07bb8227c4cb29cafe023d864099dedfe04f1a5d927"
	testExponent = "10001"
)

func TestKnownVector(t *testing.T) {
	// 由原 security.js（testdata/security.js）对同一公钥计算得出
	want := "2c67a1a62e8caa8a874d40482c43fabc9d7bc4f6ae781a5242f9f9a6501b065343832800a5f6326d18fcda80824318be" +
		"5810f3e2c96c70e4d1d4704f9387e498a59ffd5f6a0150b76699ed7babf6e686d7e4ab063ea3a034ce612ae490d8e5641c" +
		"2b1458b8b415eeee2a564a170b97169e319a3b61994b5616d258e99501f4e9"
	got, err := encryptCASPassword(testModulus, testExponent, "Passw0rd!")
	if err != nil || got != want {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestRejectsWideCharacters(t *testing.T) {
	if _, err := encryptCASPassword(testModulus, testExponent, "密码"); err == nil || !strings.Contains(err.Error(), "ASCII") {
		t.Fatalf("expected ASCII error, got %v", err)
	}
}

// TestMatchesOriginalJavaScript 与原版 security.js 逐个比对（需要 Node.js）。
func TestMatchesOriginalJavaScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("需要 Node.js")
	}
	rng := rand.New(rand.NewSource(2464))
	passwords := []string{"", "a", "Passw0rd!", strings.Repeat("x", 130), "éÿ"}
	for range 30 {
		b := make([]byte, 1+rng.Intn(80))
		for i := range b {
			b[i] = byte(33 + rng.Intn(94))
		}
		passwords = append(passwords, string(b))
	}

	runner := filepath.Join(t.TempDir(), "runner.js")
	script := `
const fs = require("fs"), vm = require("vm");
const ctx = {}; vm.createContext(ctx);
vm.runInContext(fs.readFileSync(process.argv[2], "utf8").replace(/^\uFEFF/, ""), ctx);
const [m, e, pws] = JSON.parse(fs.readFileSync(0, "utf8"));
console.log(JSON.stringify(pws.map((p) => ctx.get_cas_pwd(m, e, p))));
`
	if err := os.WriteFile(runner, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	input, _ := json.Marshal([]any{testModulus, testExponent, passwords})
	cmd := exec.Command(node, runner, filepath.Join("testdata", "security.js"))
	cmd.Stdin = strings.NewReader(string(input))
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	if err := json.Unmarshal(out, &want); err != nil {
		t.Fatal(err)
	}
	for i, pw := range passwords {
		got, err := encryptCASPassword(testModulus, testExponent, pw)
		if err != nil || got != want[i] {
			t.Fatalf("password %q: got %q (%v), want %q", pw, got, err, want[i])
		}
	}
}
