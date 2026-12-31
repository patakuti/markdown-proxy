package smb

import (
	"reflect"
	"testing"
)

func TestHostAllowed(t *testing.T) {
	allowed := SplitHosts(" fileserver, NAS.example.com,,wsl.localhost ")
	if want := []string{"fileserver", "NAS.example.com", "wsl.localhost"}; !reflect.DeepEqual(allowed, want) {
		t.Fatalf("SplitHosts = %q", allowed)
	}
	for _, h := range []string{"fileserver", "FILESERVER", "nas.example.com", "wsl.localhost"} {
		if !HostAllowed(allowed, h) {
			t.Errorf("%q must be allowed", h)
		}
	}
	for _, h := range []string{"", "evil", "fileserver.evil.com", "evil.fileserver", "nas", "fileserver.", "fileserver@SSL", "fileserver@8080", `\fileserver`, "?", "."} {
		if HostAllowed(allowed, h) {
			t.Errorf("%q must not be allowed", h)
		}
	}
	// a bad entry must not allow a special name
	if HostAllowed([]string{"?", ".", ""}, "?") || HostAllowed([]string{""}, "") {
		t.Error("special names must never be allowed")
	}
	if HostAllowed(nil, "fileserver") {
		t.Error("nothing is allowed by default")
	}
}

func TestParse(t *testing.T) {
	for in, want := range map[string][2]string{ // UNC, URL
		"fs/docs":            {`\\fs\docs\`, "/smb/fs/docs/"},
		"fs/docs/":           {`\\fs\docs\`, "/smb/fs/docs/"},
		"fs/C$/a.md":         {`\\fs\C$\a.md`, "/smb/fs/C$/a.md"},
		"fs/docs/sub/":       {`\\fs\docs\sub`, "/smb/fs/docs/sub/"},
		"fs/docs/日本 語#1%.md": {`\\fs\docs\日本 語#1%.md`, "/smb/fs/docs/%E6%97%A5%E6%9C%AC%20%E8%AA%9E%231%25.md"},
		"fs/docs/..a/b..md":  {`\\fs\docs\..a\b..md`, "/smb/fs/docs/..a/b..md"},
	} {
		p, err := Parse(in)
		if err != nil || p.UNC() != want[0] || p.URL() != want[1] {
			t.Errorf("Parse(%q) = %q, %q, %v; want %q", in, p.UNC(), p.URL(), err, want)
		}
	}
	for _, in := range []string{
		"", "fs", "fs/", "/fs/docs", "fs//docs", "fs/docs//a", "?/UNC/evil/x", "./pipe/x",
		"fs/..", "fs/docs/../x", "fs/docs/./x", "fs/docs/.. /x", "fs/docs/.../x",
		`fs/docs/..\..\x`, `fs/docs\x`, "fs/docs/a.md:stream", "fs/docs/a.md::$DATA",
		"fs/docs/a\x00.md", "fs/docs/a*", "fs/IPC$/x", "fs/pipe/x", "fs/mailslot/x",
	} {
		if p, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) = %q, want an error", in, p.UNC())
		}
	}
}

func TestFromInput(t *testing.T) {
	for _, in := range []string{`\\fs\docs\a.md`, "//fs/docs/a.md", "smb://fs/docs/a.md", "SMB://fs/docs/a.md"} {
		p, ok, err := FromInput(in)
		if !ok || err != nil || p.UNC() != `\\fs\docs\a.md` {
			t.Errorf("FromInput(%q) = %q, %v, %v", in, p.UNC(), ok, err)
		}
	}
	for _, in := range []string{`C:\a.md`, "/home/a.md", "a.md", "https://fs/docs"} {
		if _, ok, _ := FromInput(in); ok {
			t.Errorf("FromInput(%q): not a share", in)
		}
	}
	for _, in := range []string{`\\?\UNC\fs\docs`, `\\.\pipe\x`, `\\fs`} {
		if _, ok, err := FromInput(in); !ok || err == nil {
			t.Errorf("FromInput(%q) must be an error", in)
		}
	}
}
