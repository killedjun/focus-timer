// Generates Win32 icon/version resources as an AMD64 COFF object, using only Go's standard library.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"
)

var le = binary.LittleEndian

type config struct {
	Version          string `json:"version"`
	Icon             string `json:"icon"`
	FileDescription  string `json:"fileDescription"`
	ProductName      string `json:"productName"`
	OriginalFilename string `json:"originalFilename"`
}

func word(b []byte, at int, v uint16)  { le.PutUint16(b[at:], v) }
func dword(b []byte, at int, v uint32) { le.PutUint32(b[at:], v) }
func align(n int) int                  { return (n + 3) &^ 3 }

func text(s string) []byte {
	units := append(utf16.Encode([]rune(s)), 0)
	b := make([]byte, len(units)*2)
	for i, v := range units {
		word(b, 2*i, v)
	}
	return b
}

func block(key string, value []byte, valueLength, kind uint16, children ...[]byte) []byte {
	keyBytes := text(key)
	valueAt := align(6 + len(keyBytes))
	b := make([]byte, valueAt)
	copy(b[6:], keyBytes)
	b = append(b, value...)
	for _, child := range children {
		b = append(b, make([]byte, align(len(b))-len(b))...)
		b = append(b, child...)
	}
	word(b, 0, uint16(len(b)))
	word(b, 2, valueLength)
	word(b, 4, kind)
	return b
}

func versionResource(c config) ([]byte, error) {
	parts := strings.Split(c.Version, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("version must be x.y.z")
	}
	var version [4]uint16
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 16)
		if err != nil {
			return nil, err
		}
		version[i] = uint16(n)
	}
	fixed := make([]byte, 52)
	dword(fixed, 0, 0xfeef04bd)
	dword(fixed, 4, 0x00010000)
	ms := uint32(version[0])<<16 | uint32(version[1])
	ls := uint32(version[2])<<16 | uint32(version[3])
	dword(fixed, 8, ms)
	dword(fixed, 12, ls)
	dword(fixed, 16, ms)
	dword(fixed, 20, ls)
	dword(fixed, 24, 0x3f)
	dword(fixed, 32, 0x00040004)
	dword(fixed, 36, 1)
	var fields [][]byte
	for _, field := range [][2]string{
		{"FileDescription", c.FileDescription}, {"FileVersion", c.Version + ".0"},
		{"ProductName", c.ProductName}, {"ProductVersion", c.Version + ".0"},
		{"OriginalFilename", c.OriginalFilename}, {"LegalCopyright", "Copyright (c) 2026 FocusTimer contributors"},
	} {
		v := text(field[1])
		fields = append(fields, block(field[0], v, uint16(len(v)/2), 1))
	}
	stringsBlock := block("StringFileInfo", nil, 0, 1, block("040904B0", nil, 0, 1, fields...))
	translation := []byte{0x09, 0x04, 0xb0, 0x04}
	varsBlock := block("VarFileInfo", nil, 0, 1, block("Translation", translation, 4, 0))
	return block("VS_VERSION_INFO", fixed, 52, 0, stringsBlock, varsBlock), nil
}

func makeIcon() ([]byte, []byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			dx, dy := x-16, y-17
			if dx*dx+dy*dy <= 169 {
				img.SetNRGBA(x, y, color.NRGBA{R: 225, G: 63, B: 69, A: 255})
			}
			if y >= 3 && y <= 7 && x >= 11 && x <= 21 {
				img.SetNRGBA(x, y, color.NRGBA{R: 35, G: 150, B: 80, A: 255})
			}
			if (x == 16 && y >= 10 && y <= 17) || (y == 17 && x >= 16 && x <= 22) {
				img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
	}
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, img); err != nil {
		return nil, nil, err
	}
	payload := pngData.Bytes()
	ico := make([]byte, 22)
	word(ico, 2, 1)
	word(ico, 4, 1)
	ico[6] = 32
	ico[7] = 32
	word(ico, 10, 1)
	word(ico, 12, 32)
	dword(ico, 14, uint32(len(payload)))
	dword(ico, 18, 22)
	return append(ico, payload...), payload, nil
}

type resource struct {
	kind, id uint32
	data     []byte
}

func coff(resources []resource) []byte {
	// Root -> numeric type -> numeric name -> language -> data entry.
	types := []uint32{}
	for _, r := range resources {
		if len(types) == 0 || types[len(types)-1] != r.kind {
			types = append(types, r.kind)
		}
	}
	offset := 16 + 8*len(types)
	typeDirs := make(map[uint32]int)
	for _, kind := range types {
		count := 0
		for _, r := range resources {
			if r.kind == kind {
				count++
			}
		}
		typeDirs[kind] = offset
		offset += 16 + 8*count
	}
	langDirs := make([]int, len(resources))
	for i := range resources {
		langDirs[i] = offset
		offset += 24
	}
	dataEntries := make([]int, len(resources))
	for i := range resources {
		dataEntries[i] = offset
		offset += 16
	}
	blobs := make([]int, len(resources))
	for i, r := range resources {
		offset = align(offset)
		blobs[i] = offset
		offset += len(r.data)
	}
	raw := make([]byte, align(offset))
	word(raw, 14, uint16(len(types)))
	for i, kind := range types {
		dword(raw, 16+i*8, kind)
		dword(raw, 20+i*8, uint32(typeDirs[kind])|0x80000000)
		j := 0
		for n, r := range resources {
			if r.kind != kind {
				continue
			}
			dword(raw, typeDirs[kind]+16+j*8, r.id)
			dword(raw, typeDirs[kind]+20+j*8, uint32(langDirs[n])|0x80000000)
			j++
		}
		word(raw, typeDirs[kind]+14, uint16(j))
	}
	for i, r := range resources {
		word(raw, langDirs[i]+14, 1)
		dword(raw, langDirs[i]+16, 0x409)
		dword(raw, langDirs[i]+20, uint32(dataEntries[i]))
		dword(raw, dataEntries[i], uint32(blobs[i]))
		dword(raw, dataEntries[i]+4, uint32(len(r.data)))
		copy(raw[blobs[i]:], r.data)
	}
	const rawAt = 60
	relocAt := rawAt + len(raw)
	symbolAt := relocAt + 10*len(resources)
	b := make([]byte, symbolAt+18+4)
	word(b, 0, 0x8664)
	word(b, 2, 1)
	dword(b, 8, uint32(symbolAt))
	dword(b, 12, 1)
	copy(b[20:], ".rsrc")
	dword(b, 36, uint32(len(raw)))
	dword(b, 40, rawAt)
	dword(b, 44, uint32(relocAt))
	word(b, 52, uint16(len(resources)))
	dword(b, 56, 0x40000040)
	copy(b[rawAt:], raw)
	for i, entry := range dataEntries {
		dword(b, relocAt+10*i, uint32(entry))
		word(b, relocAt+10*i+8, 3) // IMAGE_REL_AMD64_ADDR32NB.
	}
	copy(b[symbolAt:], ".rsrc")
	word(b, symbolAt+12, 1)
	b[symbolAt+16] = 3
	dword(b, symbolAt+18, 4)
	return b
}

func generate(root string) error {
	configPath := filepath.Join(root, "winres", "winres.json")
	b, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	var c config
	if err := json.Unmarshal(b, &c); err != nil {
		return err
	}
	icon, payload, err := makeIcon()
	if err != nil {
		return err
	}
	iconPath := filepath.Join(filepath.Dir(configPath), c.Icon)
	if err := os.WriteFile(iconPath, icon, 0644); err != nil {
		return err
	}
	version, err := versionResource(c)
	if err != nil {
		return err
	}
	group := make([]byte, 20)
	word(group, 2, 1)
	word(group, 4, 1)
	copy(group[6:18], icon[6:18])
	word(group, 18, 1)
	manifest := []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"><assemblyIdentity name="FocusTimer" version="` + c.Version + `.0" type="win32" processorArchitecture="amd64"/><dependency><dependentAssembly><assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/></dependentAssembly></dependency><trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo></assembly>`)
	obj := coff([]resource{{3, 1, payload}, {14, 101, group}, {16, 1, version}, {24, 1, manifest}})
	path := filepath.Join(root, "cmd", "timer", "resources_windows_amd64.syso")
	if err := os.WriteFile(path, obj, 0644); err != nil {
		return err
	}
	fmt.Printf("Generated %s and %s (version %s)\n", iconPath, path, c.Version)
	return nil
}

func main() {
	root := flag.String("root", ".", "project root")
	flag.Parse()
	if err := generate(*root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
