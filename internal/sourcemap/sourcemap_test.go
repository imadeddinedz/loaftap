package sourcemap

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func encodeVLQ(val int) string {
	var v int
	if val < 0 {
		v = ((-val) << 1) + 1
	} else {
		v = val << 1
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var b strings.Builder
	for {
		digit := v & 31
		v >>= 5
		if v > 0 {
			digit |= 32
		}
		b.WriteByte(alphabet[digit])
		if v == 0 {
			break
		}
	}
	return b.String()
}

func TestParseAndLookupVLQ(t *testing.T) {
	// Map line 0 col 0 -> src/cart.ts line 10 col 2 symbol "renderCart"
	// Map line 1 col 14 -> src/cart.ts line 14 col 4 symbol "checkoutLoop"
	line0 := encodeVLQ(0) + encodeVLQ(0) + encodeVLQ(10) + encodeVLQ(2) + encodeVLQ(0)
	line1 := encodeVLQ(14) + encodeVLQ(0) + encodeVLQ(4) + encodeVLQ(2) + encodeVLQ(1)
	rawMap := map[string]any{
		"version": 3,
		"file":    "bundle.js",
		"sources": []string{"src/cart.ts"},
		"sourcesContent": []string{
			strings.Repeat("\n", 14) + "function checkoutLoop() {\n  heavySpin();\n}\n",
		},
		"names":    []string{"renderCart", "checkoutLoop"},
		"mappings": line0 + ";" + line1,
	}
	b, _ := json.Marshal(rawMap)
	sm, err := Parse(b)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	file, line, col, sym, snip, ok := sm.Lookup(1, 20)
	if !ok {
		t.Fatal("expected lookup match on line 1")
	}
	if file != "src/cart.ts" || line != 15 || col != 4 || sym != "checkoutLoop" {
		t.Fatalf("unexpected lookup: file=%s line=%d col=%d sym=%s", file, line, col, sym)
	}
	if !strings.Contains(snip, "function checkoutLoop()") {
		t.Fatalf("expected source snippet context, got %q", snip)
	}
}

func TestInlineResolverAndCharPos(t *testing.T) {
	line0 := encodeVLQ(0) + encodeVLQ(0) + encodeVLQ(2) + encodeVLQ(0) + encodeVLQ(0)
	rawMap := fmt.Sprintf(`{"version":3,"sources":["src/app.ts"],"sourcesContent":["// 1\n// 2\nexport function run() {}\n"],"names":["run"],"mappings":%q}`, line0)
	dataURI := "data:application/json;base64," + base64.StdEncoding.EncodeToString([]byte(rawMap))
	js := "const init=1;\nexport function run(){}\n//# sourceMappingURL=" + dataURI + "\n"

	res := NewResolver(nil, 0)
	res.AddScriptSource("http://127.0.0.1/app.js", js)

	// Point into line 0 (index 6)
	file, origLine, _, sym, _, ok := res.LookupCharPos("http://127.0.0.1/app.js", 6)
	if !ok || file != "src/app.ts" || origLine != 3 || sym != "run" {
		t.Fatalf("Resolver lookup failed: ok=%v file=%s line=%d sym=%s", ok, file, origLine, sym)
	}

	zLine, zCol := CharPosToLineCol(js, 16)
	if zLine != 1 || zCol != 2 {
		t.Fatalf("CharPosToLineCol(16) = (%d,%d), want (1,2)", zLine, zCol)
	}
}
