package web

import (
	"strings"
	"testing"
)

func TestWizardEveryFieldCompiles(t *testing.T) {
	sample := map[string]string{
		"w_pref": "203.0.113.0/24", "w_plen": "24", "w_src": "198.51.100.0/24", "w_proto": "bgp",
		"w_dist": "20", "w_scope": "0", "w_tscope": "1000", "w_pref2": "100", "w_med": "100",
		"w_tag": "10", "w_comm": "65000:100", "w_lcomm": "65000:1:2", "w_rt": "65000:100",
		"w_soo": "65000:100", "w_fam": "ipv6", "w_match": "only community 65000:100",
		"w_oras": "65001", "w_fas": "65001", "w_contains": "64512", "w_pathlen": "> 8",
		"w_arp": "203.0.113.0/24", "w_adist": "120", "w_atag": "10", "w_w": "100",
		"w_lp": "200", "w_pp": "3", "w_ppp": "65000", "w_amed": "50", "w_com": "65000:100",
		"w_acom": "65000:666", "w_alcom": "65000:1:2",
	}
	for _, tab := range wzTabs {
		for _, f := range tab.Fields {
			if !f.One {
				continue
			}
			v, ok := sample[f.Key]
			if !ok {
				t.Fatalf("%s has no sample", f.Key)
			}
			line := wzRule(f, v)
			if line == "" {
				t.Fatalf("%s produced no rule", f.Key)
			}
			for _, dir := range []polDir{polImport, polExport} {
				if _, _, err := wzCompile(line, dir); err != nil {
					t.Fatalf("%s (%q): %v", f.Key, line, err)
				}
			}
		}
	}
}

func TestWizardPreview(t *testing.T) {
	in := "only prefix 203.0.113.0/24\nlocal-pref 200\n"
	lines, bird, err := wzCompile(in, polExport)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("want 2 lines, got %v", lines)
	}
	if !strings.Contains(bird, "bgp_local_pref = 200;") {
		t.Fatalf("local-pref missing in %q", bird)
	}
	if !strings.Contains(bird, "203.0.113.0/24") {
		t.Fatalf("prefix missing in %q", bird)
	}
	if _, _, err := wzCompile("prefix-len = 24", polImport); err == nil {
		t.Fatal("bare term without only must fail")
	}
}
