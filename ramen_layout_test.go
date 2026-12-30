package main

import (
	"encoding/xml"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// These regressions cover the unified scene structure and its accessibility contract.
func TestRamenLayoutAccessibilityRegressions(t *testing.T) {
	s, _ := buildReal(t)
	page := read(t, filepath.Join(s.outDir, "ramen", "index.html"))
	css := read(t, filepath.Join(s.outDir, "ramen", "style.css"))
	deck := read(t, filepath.Join(s.outDir, "ramen", "deck.js"))

	t.Run("bowl insert and deck share one counter workspace", func(t *testing.T) {
		for marker, want := range map[string]int{
			`<header class="neon-sign">`:                      1,
			`<div class="bowl-workspace">`:                    1,
			`<section class="order-ticket"`:                   1,
			`<fieldset class="ingredient-picker"`:             1,
			`id="order-title"`:                                1,
			`type="radio" name="ingredient"`:                  4,
			`class="ingredient ingredient-`:                   4,
			`<div class="bowl-column">`:                       1,
			`<section class="cyberdeck"`:                      1,
			`<div class="counter-shelf counter-shelf-menu">`:  1,
			`<div class="counter-shelf counter-shelf-notes">`: 1,
			`<section class="notes-panel"`:                    1,
		} {
			if got := strings.Count(page, marker); got != want {
				t.Errorf("count of %q = %d, want %d", marker, got, want)
			}
		}
		previous := -1
		for _, marker := range []string{
			`<header class="neon-sign">`,
			`<div class="bowl-workspace">`,
			`<div class="bowl-column">`,
			`<div class="scene-art">`,
			`<section class="order-ticket"`,
			`<section class="cyberdeck"`,
			`<div class="counter-still-life">`,
			`<div class="counter-shelf counter-shelf-menu">`,
			`<section class="wall-menu"`,
			`<section class="receipt-panel"`,
			`<div class="counter-shelf counter-shelf-notes">`,
			`<section class="notes-panel"`,
			`<section class="contact-panel"`,
			`<footer class="back-door">`,
		} {
			index := strings.Index(page, marker)
			if index < 0 {
				t.Errorf("missing structural marker %q", marker)
				continue
			}
			if index <= previous {
				t.Errorf("marker %q is out of scene order", marker)
			}
			previous = index
		}
		workspace := strings.Index(page, `<div class="bowl-workspace">`)
		deckIndex := strings.Index(page, `<section class="cyberdeck"`)
		lowerContent := strings.Index(page, `<div class="counter-still-life">`)
		if workspace < 0 || deckIndex < workspace || deckIndex > lowerContent {
			t.Error("cyberdeck must be inside the bowl counter workspace, before lower content")
		}
		for _, name := range []string{"broth", "noodles", "egg", "scallions"} {
			for _, fragment := range []string{
				`id="pick-` + name + `"`,
				`<label for="pick-` + name + `">`,
				`class="ingredient ingredient-` + name + `"`,
			} {
				if !strings.Contains(page, fragment) {
					t.Errorf("missing %s", fragment)
				}
			}
			if !strings.Contains(css, `.ramen-bar:has(#pick-`+name+`:checked) .ingredient-`+name) {
				t.Errorf("missing inspection selector for %s", name)
			}
			if !strings.Contains(css, `[data-node="`+name+`"][aria-pressed="true"]`) {
				t.Errorf("missing composable patch selector for %s", name)
			}
		}
		for _, fragment := range []string{
			"--inspection-glow:",
			"--patch-glow:",
			"filter: var(--ingredient-tone) drop-shadow(var(--inspection-glow)) drop-shadow(var(--patch-glow))",
		} {
			if !strings.Contains(css, fragment) {
				t.Errorf("inspection and patch light do not compose: missing %q", fragment)
			}
		}
	})

	t.Run("decorative keypad stays separate from puzzle inputs", func(t *testing.T) {
		controls := regexp.MustCompile(`(?s)<div class="deck-controls" aria-hidden="true">(.*?)<p class="deck-hardware-label"`).FindStringSubmatch(page)
		if len(controls) != 2 {
			t.Fatal("missing aria-hidden decorative control cluster")
		}
		if strings.Contains(controls[1], "<button") {
			t.Error("decorative hardware must not add a second interactive control set")
		}
		if strings.Contains(page, "data-key=") {
			t.Error("legacy arbitrary keyboard cells remain")
		}
		start := strings.Index(page, `<div class="deck-keypad">`)
		if start < 0 {
			t.Fatal("missing compact numeric keypad")
		}
		end := strings.Index(page[start:], "</div>")
		if end < 0 {
			t.Fatal("unterminated compact numeric keypad")
		}
		keypad := page[start : start+end]
		if got := strings.Count(keypad, "<span"); got != 12 {
			t.Errorf("decorative keypad keys = %d, want 12", got)
		}
		for _, fragment := range []string{`class="deck-dial-cluster"`, `class="deck-dial-label">GAIN</span>`, `class="deck-leds"`} {
			if !strings.Contains(page, fragment) {
				t.Errorf("missing intentional hardware detail %q", fragment)
			}
		}
		if got := strings.Count(page, `data-node="`); got != 7 {
			t.Errorf("interactive network nodes = %d, want 7", got)
		}
	})

	t.Run("stable flexible container layout", func(t *testing.T) {
		start := strings.Index(css, ".bar-layout {")
		if start < 0 {
			t.Fatal("missing .bar-layout rule")
		}
		end := strings.Index(css[start:], "}")
		if end < 0 {
			t.Fatal("unterminated .bar-layout rule")
		}
		block := css[start : start+end]
		for _, fragment := range []string{
			"width: min(100%, 1600px)",
			"container-name: ramen",
			"container-type: inline-size",
			"overflow: visible",
		} {
			if !strings.Contains(block, fragment) {
				t.Errorf("bar layout lacks %q", fragment)
			}
		}
		if strings.Contains(block, "overflow: hidden") {
			t.Error("bar layout can clip focused objects or lower grids")
		}
		for _, rejected := range []string{
			"calc(150svh - 240px)", "2200px", "42svh", "position: sticky",
			"grid-area: 1 / 1", "grid-template-areas", "xMidYMax slice",
			"scene-frame", "scene-fixtures", "deck-shelf", `class="deck-art"`,
			`viewBox="0 0 1000 600"`, "@container deck (min-width: 900px)",
			"justify-self: end; width: min(100%, 560px)", "aria-current",
		} {
			if strings.Contains(css+page+deck, rejected) {
				t.Errorf("rejected layout/selection pattern remains: %q", rejected)
			}
		}
		if matched := regexp.MustCompile(`minmax\([1-9][0-9]*px`).FindString(css); matched != "" {
			t.Errorf("fixed positive grid minimum remains: %s", matched)
		}
		for _, fragment := range []string{
			"@container ramen (min-width: 1100px)",
			"@container deck (max-width: 480px)",
			"repeat(auto-fit, minmax(min(100%, clamp(4.5rem, 25cqw, 6.75rem)), 1fr))",
			"grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr)",
			"grid-template-columns: minmax(0, 1.25fr) minmax(0, 0.75fr)",
			".order-ticket { justify-self: center; width: min(84.44%, 560px); margin: 0 15.56% 0 0; }",
			".cyberdeck { display: flex; flex-direction: column; justify-content: flex-end; align-self: end; max-width: none; margin: 0; }",
			".ramen-bar .cyberdeck .deck-caption { order: -1; margin: 0 0 9px; }",
			".deck-keypad {",
			".deck-dial {",
			".deck-network button:active:not(:disabled)",
			"min-height: 52px",
			"font: 700 11px/1.2",
			".deck-shell-detail-top",
			".deck-shell-detail-bottom",
			"width: 140px; height: 20px",
			"width: 98px; height: 14px",
		} {
			if !strings.Contains(css, fragment) {
				t.Errorf("missing container-aware rule %q", fragment)
			}
		}
		if !strings.Contains(page, `preserveAspectRatio="xMidYMid meet"`) || strings.Contains(page, `preserveAspectRatio="xMidYMax slice"`) {
			t.Error("counter artwork must remain aspect-preserved and contained")
		}
	})

	t.Run("patch semantics no-JS and port accessibility", func(t *testing.T) {
		if got := strings.Count(page, `aria-pressed="false"`); got != 4 {
			t.Errorf("initial ingredient aria-pressed buttons = %d, want 4", got)
		}
		if got := strings.Count(page, `data-node="`); got != 7 {
			t.Errorf("network nodes = %d, want 7", got)
		}
		buttons := regexp.MustCompile(`<button\b[^>]*data-node="([^"]+)"[^>]*>`).FindAllStringSubmatch(page, -1)
		if len(buttons) != 7 {
			t.Fatalf("native network buttons = %d, want 7", len(buttons))
		}
		for _, match := range buttons {
			tag, name := match[0], match[1]
			if !strings.Contains(tag, `type="button"`) {
				t.Errorf("%s is not a native type=button control", name)
			}
			ingredient := strings.Contains(" broth noodles egg scallions ", " "+name+" ")
			if ingredient && !strings.Contains(tag, `aria-pressed="false"`) {
				t.Errorf("%s lacks its initial toggle state", name)
			}
			if !ingredient && strings.Contains(tag, "aria-pressed") {
				t.Errorf("momentary node %s has inappropriate toggle semantics", name)
			}
		}
		if !strings.Contains(deck, `setAttribute("aria-pressed"`) || !strings.Contains(css, `[aria-pressed="true"]`) {
			t.Error("ingredient patching must use aria-pressed in script and styles")
		}
		if !strings.Contains(page, `role="status" aria-live="polite" aria-atomic="true"`) {
			t.Error("network response must remain an atomic polite live status")
		}
		links := regexp.MustCompile(`<a\b[^>]*>`).FindAllString(page, -1)
		daniel, hidden := 0, 0
		for _, link := range links {
			if !strings.Contains(link, `href="https://danielrunge.dk/#ramen-bar"`) {
				continue
			}
			daniel++
			if strings.Contains(link, " hidden") {
				hidden++
			}
		}
		if daniel != 2 || hidden != 2 {
			t.Errorf("Daniel links total/hidden = %d/%d, want 2/2", daniel, hidden)
		}
		if strings.Contains(strings.ToLower(page), "<noscript") {
			t.Error("ramen must not contain a literal noscript tag")
		}
		if !strings.Contains(page, "Manual deck mode.") {
			t.Error("missing manual no-JS deck message")
		}
		for _, fragment := range []string{
			".deck-connection { position: absolute; right: 8px;",
			".deck-connection { right: 6px; bottom: 64px; width: 32px; height: 32px; }",
			".deck-connection:focus-visible { outline-offset: 2px; }",
			".ramen-bar :is(.order-ticket, .notes-panel, .receipt-paper, .contact-slip) :focus-visible",
			"outline: 3px solid #5c1f3d",
			"color: #453d38",
			"color: #51483f",
			"color: #49453f",
		} {
			if !strings.Contains(css, fragment) {
				t.Errorf("missing accessibility rule %q", fragment)
			}
		}
	})

	t.Run("reduced motion disables scene and puzzle transitions", func(t *testing.T) {
		start := strings.Index(css, "@media (prefers-reduced-motion: reduce)")
		if start < 0 {
			t.Fatal("missing reduced-motion query")
		}
		block := css[start:]
		for _, fragment := range []string{
			"html { scroll-behavior: auto; }",
			"animation: none !important",
			"transition: none !important",
			".deck-controls { transform: none !important; }",
		} {
			if !strings.Contains(block, fragment) {
				t.Errorf("reduced-motion rule lacks %q", fragment)
			}
		}
	})
}

func ramenStaticNodeWidth(deckWidth float64) float64 {
	// Static 16px-root model of the auto-fit rule and the two existing padding modes.
	contentWidth := deckWidth - 108
	if deckWidth <= 480 {
		contentWidth = deckWidth - 58
	}
	basis := math.Min(108, math.Max(72, deckWidth*0.25)) // clamp(4.5rem, 25cqw, 6.75rem).
	tracks := int(math.Floor((contentWidth + 6) / (basis + 6)))
	if tracks < 1 {
		tracks = 1
	}
	if tracks > 4 { // Four ingredient buttons; auto-fit collapses unused tracks.
		tracks = 4
	}
	return (contentWidth - float64(tracks-1)*6) / float64(tracks)
}

func TestRamenWidePolishStaticGeometry(t *testing.T) {
	t.Run("insert center follows the bowl rim", func(t *testing.T) {
		const rightMarginRatio = 0.1556
		const widthRatio = 0.8444
		const rimCenterRatio = 380.0 / 900.0
		for _, columnWidth := range []float64{598, 656.6, 703.2, 745, 883.2} {
			ticketWidth := math.Min(columnWidth*widthRatio, 560)
			marginRight := columnWidth * rightMarginRatio
			if ticketWidth+marginRight > columnWidth+0.01 {
				t.Errorf("insert and margin exceed %.1fpx column: %.1f + %.1f", columnWidth, ticketWidth, marginRight)
			}
			center := (columnWidth-ticketWidth-marginRight)/2 + ticketWidth/2
			want := columnWidth * rimCenterRatio
			if math.Abs(center-want) > 0.05 {
				t.Errorf("insert center at %.1fpx column = %.3f, want rim center %.3f", columnWidth, center, want)
			}
		}
	})

	t.Run("node tracks avoid mode cliffs", func(t *testing.T) {
		for _, deckWidth := range []float64{224, 264, 334, 437.76, 469.6, 496.6, 588.8, 742.7, 901.12, 902} {
			if width := ramenStaticNodeWidth(deckWidth); width < 70 || math.IsNaN(width) || math.IsInf(width, 0) {
				t.Errorf("deck %.1fpx has unreadable/invalid static node width %.2f", deckWidth, width)
			}
		}
		for deckWidth := 224.0; deckWidth <= 950; deckWidth++ {
			step := math.Abs(ramenStaticNodeWidth(deckWidth) - ramenStaticNodeWidth(deckWidth-1))
			if step > 40 {
				t.Errorf("node width jumps %.2fpx at deck width %.0f", step, deckWidth)
			}
		}
		if step := math.Abs(ramenStaticNodeWidth(480) - ramenStaticNodeWidth(481)); step > 20 {
			t.Errorf("compact/default boundary still jumps %.2fpx", step)
		}
		if step := math.Abs(ramenStaticNodeWidth(900) - ramenStaticNodeWidth(901)); step > 1 {
			t.Errorf("former internal-mode boundary still jumps %.2fpx", step)
		}
	})
}

func ramenLuminance(t *testing.T, hex string) float64 {
	t.Helper()
	if len(hex) != 7 || hex[0] != '#' {
		t.Fatalf("invalid color %q", hex)
	}
	var channels [3]float64
	for i := 0; i < 3; i++ {
		value, err := strconv.ParseUint(hex[1+i*2:3+i*2], 16, 8)
		if err != nil {
			t.Fatalf("invalid color %q: %v", hex, err)
		}
		channel := float64(value) / 255
		if channel <= 0.04045 {
			channels[i] = channel / 12.92
		} else {
			channels[i] = math.Pow((channel+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*channels[0] + 0.7152*channels[1] + 0.0722*channels[2]
}

func ramenContrastRatio(t *testing.T, a, b string) float64 {
	t.Helper()
	la, lb := ramenLuminance(t, a), ramenLuminance(t, b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func TestRamenButtonFollowupRegressions(t *testing.T) {
	s, _ := buildReal(t)
	css := read(t, filepath.Join(s.outDir, "ramen", "style.css"))

	t.Run("compact label fit accounts for button chrome", func(t *testing.T) {
		start := strings.Index(css, "@container deck (max-width: 480px)")
		if start < 0 {
			t.Fatal("missing compact deck container rule")
		}
		compact := css[start:]
		for _, fragment := range []string{
			".deck-network button { padding-inline: 3px; }",
			"min-height: 52px",
			"font: 700 11px/1.2",
			"repeat(auto-fit, minmax(min(100%, clamp(4.5rem, 25cqw, 6.75rem)), 1fr))",
			"* { box-sizing: border-box; }",
		} {
			if !strings.Contains(css, fragment) {
				t.Errorf("missing label-fit contract %q", fragment)
			}
		}
		if !strings.Contains(compact, ".deck-network button { padding-inline: 3px; }") {
			t.Error("3px inline padding must be scoped to the compact deck rule")
		}

		// IBM Plex Mono's 0.6em advance plus the existing tracking, in CSS pixels.
		labels := []struct {
			name  string
			width float64
		}{
			{"SCALLIONS", 9 * (11*0.6 + 11*0.025)},
			{"diagnostic", 10 * (9*0.6 + 9*0.04)},
			{"unpatched", 9 * (9*0.6 + 9*0.04)},
			{"ichiban", 7 * (11*0.6 + 11*0.025)},
		}
		for deckWidth := 224; deckWidth <= 480; deckWidth++ {
			outerWidth := ramenStaticNodeWidth(float64(deckWidth))
			textWidth := outerWidth - 2 /* two 1px borders */ - 2*3 /* compact inline padding */
			for _, label := range labels {
				if textWidth+0.0001 < label.width {
					t.Fatalf("deck %d: %s needs %.3fpx but has only %.3fpx after chrome (outer %.3fpx)", deckWidth, label.name, label.width, textWidth, outerWidth)
				}
			}
		}
		outerWidth := ramenStaticNodeWidth(286)
		textWidth := outerWidth - 2 - 2*3
		if math.Abs(outerWidth-72) > 0.001 || math.Abs(textWidth-64) > 0.001 {
			t.Errorf("deck 286 outer/text width = %.3f/%.3f, want 72/64", outerWidth, textWidth)
		}
		oldTextWidth := outerWidth - 2 - 2*6
		if oldTextWidth >= labels[0].width {
			t.Error("label-fit regression does not distinguish the old 6px padding")
		}
		t.Logf("deck 286: outer %.2fpx, compact text box %.2fpx, SCALLIONS %.3fpx; old text box %.2fpx", outerWidth, textWidth, labels[0].width, oldTextWidth)
	})

	t.Run("resting border contrast includes composited screen", func(t *testing.T) {
		if !strings.Contains(css, "border: 1px solid #608d92") || strings.Contains(css, "border: 1px solid #37656a") {
			t.Error("resting node border must use the lighter #608d92 and drop #37656a")
		}
		for _, fragment := range []string{
			".deck-network button:hover:not(:disabled)",
			".deck-network button[aria-pressed=\"true\"]",
			".deck-network button.is-found",
			".deck-network button.is-ready",
			".deck-network button:active:not(:disabled)",
			".deck-network button:disabled",
			".deck-network button:focus-visible",
		} {
			if !strings.Contains(css, fragment) {
				t.Errorf("distinct button treatment missing %q", fragment)
			}
		}
		baseRatio := ramenContrastRatio(t, "#608d92", "#031117")
		// Conservatively composite maximum radial, scanline, white, and cyan sheen layers.
		compositeRatio := ramenContrastRatio(t, "#608d92", "#1e3c41")
		if baseRatio < 4.5 {
			t.Errorf("resting border/base screen contrast = %.3f, want at least 4.5", baseRatio)
		}
		if compositeRatio < 3 {
			t.Errorf("resting border/composited screen contrast = %.3f, want at least 3", compositeRatio)
		}
		if oldRatio := ramenContrastRatio(t, "#37656a", "#031117"); oldRatio >= 3 {
			t.Errorf("contrast regression does not distinguish old border: %.3f", oldRatio)
		}
		t.Logf("resting border contrast: base %.3f:1, conservative composite %.3f:1", baseRatio, compositeRatio)
	})
}

type ramenSVGNode struct {
	XMLName  xml.Name
	Attrs    []xml.Attr     `xml:",any,attr"`
	Children []ramenSVGNode `xml:",any"`
}

func (n ramenSVGNode) attr(name string) string {
	for _, attr := range n.Attrs {
		if attr.Name.Local == name {
			return attr.Value
		}
	}
	return ""
}

func ramenSVGDescendants(n ramenSVGNode, localName string) []ramenSVGNode {
	var matches []ramenSVGNode
	for _, child := range n.Children {
		if child.XMLName.Local == localName {
			matches = append(matches, child)
		}
		matches = append(matches, ramenSVGDescendants(child, localName)...)
	}
	return matches
}

func ramenCounterSVG(t *testing.T, page string) ramenSVGNode {
	t.Helper()
	start := strings.Index(page, `<svg class="counter-illustration"`)
	if start < 0 {
		t.Fatal("missing counter illustration")
	}
	end := strings.Index(page[start:], "</svg>")
	if end < 0 {
		t.Fatal("unterminated counter illustration")
	}
	end += start + len("</svg>")
	var root ramenSVGNode
	if err := xml.Unmarshal([]byte(page[start:end]), &root); err != nil {
		t.Fatalf("invalid counter SVG XML: %v", err)
	}
	return root
}

type ramenSVGPoint struct {
	x, y float64
}

type ramenSVGRect struct {
	x, y, w, h float64
}

func ramenOrthogonalPolygon(t *testing.T, d string) []ramenSVGPoint {
	t.Helper()
	tokenPattern := regexp.MustCompile(`[A-Za-z]|-?(?:\d+(?:\.\d+)?|\.\d+)`)
	tokens := tokenPattern.FindAllString(d, -1)
	if strings.TrimSpace(tokenPattern.ReplaceAllString(d, "")) != "" {
		t.Fatalf("unsupported facade path syntax: %s", d)
	}
	var points []ramenSVGPoint
	x, y := 0.0, 0.0
	i := 0
	read := func() float64 {
		t.Helper()
		if i >= len(tokens) {
			t.Fatalf("missing coordinate in facade path: %s", d)
			return 0
		}
		value, err := strconv.ParseFloat(tokens[i], 64)
		if err != nil {
			t.Fatalf("invalid coordinate %q in facade path: %s", tokens[i], d)
			return 0
		}
		i++
		return value
	}
	for i < len(tokens) {
		command := tokens[i]
		i++
		switch command {
		case "M":
			x, y = read(), read()
			points = append(points, ramenSVGPoint{x: x, y: y})
		case "V":
			y = read()
			points = append(points, ramenSVGPoint{x: x, y: y})
		case "H":
			x = read()
			points = append(points, ramenSVGPoint{x: x, y: y})
		case "h":
			x += read()
			points = append(points, ramenSVGPoint{x: x, y: y})
		case "v":
			y += read()
			points = append(points, ramenSVGPoint{x: x, y: y})
		case "Z", "z":
			if i != len(tokens) {
				t.Fatalf("unexpected data after facade close: %s", d)
			}
		default:
			t.Fatalf("unsupported facade command %q in %s", command, d)
		}
	}
	if len(points) < 3 {
		t.Fatalf("facade has fewer than three points: %s", d)
	}
	return points
}

func ramenRectContainedByFacade(rect ramenSVGRect, facade []ramenSVGPoint) bool {
	if rect.w <= 0 || rect.h <= 0 || len(facade) < 3 {
		return false
	}
	// Facade spans are constant between adjacent vertex y-coordinates. Checking
	// every scanline slab therefore checks the continuous rectangle, not just
	// its corners. The facade is closed, so containing its interior also contains
	// the rectangle boundary.
	ys := []float64{rect.y, rect.y + rect.h}
	for _, point := range facade {
		if point.y > rect.y && point.y < rect.y+rect.h {
			ys = append(ys, point.y)
		}
	}
	sort.Float64s(ys)
	uniqueYS := ys[:0]
	for _, y := range ys {
		if len(uniqueYS) == 0 || y != uniqueYS[len(uniqueYS)-1] {
			uniqueYS = append(uniqueYS, y)
		}
	}
	for i := 0; i+1 < len(uniqueYS); i++ {
		midY := (uniqueYS[i] + uniqueYS[i+1]) / 2
		var intersections []float64
		for j, a := range facade {
			b := facade[(j+1)%len(facade)]
			if a.x != b.x {
				continue
			}
			minY, maxY := math.Min(a.y, b.y), math.Max(a.y, b.y)
			if midY > minY && midY < maxY {
				intersections = append(intersections, a.x)
			}
		}
		sort.Float64s(intersections)
		if len(intersections)%2 != 0 {
			return false
		}
		covered := rect.x
		right := rect.x + rect.w
		for j := 0; j < len(intersections); j += 2 {
			left, spanRight := intersections[j], intersections[j+1]
			if spanRight <= covered {
				continue
			}
			if left > covered {
				return false
			}
			covered = math.Max(covered, spanRight)
			if covered >= right {
				break
			}
		}
		if covered < right {
			return false
		}
	}
	return true
}

func TestRamenArtworkRegressions(t *testing.T) {
	s, _ := buildReal(t)
	page := read(t, filepath.Join(s.outDir, "ramen", "index.html"))
	css := read(t, filepath.Join(s.outDir, "ramen", "style.css"))

	t.Run("ingredient inspection and patching never change alpha", func(t *testing.T) {
		sectionStart := strings.Index(css, "/* Radio inspection dims color, never alpha;")
		if sectionStart < 0 {
			t.Fatal("missing non-opacity ingredient inspection rule")
		}
		sectionEnd := strings.Index(css[sectionStart:], "/* The deck is the second object")
		if sectionEnd < 0 {
			t.Fatal("unterminated ingredient inspection section")
		}
		section := css[sectionStart : sectionStart+sectionEnd]
		for _, fragment := range []string{
			"--ingredient-tone: brightness(1) saturate(1);",
			"--ingredient-tone: brightness(0.82) saturate(0.68);",
			"filter: var(--ingredient-tone) drop-shadow(var(--inspection-glow)) drop-shadow(var(--patch-glow));",
			"transition: filter 180ms ease;",
			"--inspection-glow: 0 0 7px rgb(255 221 142 / 0.9);",
			"--patch-glow: 0 0 9px rgb(139 244 231 / 0.9);",
		} {
			if !strings.Contains(section, fragment) {
				t.Errorf("missing opaque inspection/patch treatment %q", fragment)
			}
		}
		opacityDeclarations := regexp.MustCompile(`opacity\s*:\s*([^;]+);`).FindAllStringSubmatch(section, -1)
		if len(opacityDeclarations) != 1 || strings.TrimSpace(opacityDeclarations[0][1]) != "1" {
			t.Errorf("ingredient opacity declarations = %v, want only constant opacity: 1", opacityDeclarations)
		}
		for _, rejected := range []string{"--ingredient-opacity", "opacity(", "transition: opacity"} {
			if strings.Contains(section, rejected) {
				t.Errorf("translucent ingredient treatment remains: %q", rejected)
			}
		}
		selectedStart := strings.Index(section, ".ramen-bar:has(#pick-broth:checked)")
		patchStart := strings.Index(section, ".ramen-bar:has(#deck-network")
		if selectedStart < 0 || patchStart < selectedStart {
			t.Fatal("missing ordered inspection and patch selectors")
		}
		selected := section[selectedStart:patchStart]
		if !strings.Contains(selected, "--ingredient-tone: brightness(1) saturate(1);") {
			t.Error("selected ingredient must return to full color without changing alpha")
		}
		if strings.Contains(section[patchStart:], "--ingredient-tone") {
			t.Error("patch state must compose glow without replacing inspection color treatment")
		}
		for _, name := range []string{"broth", "noodles", "egg", "scallions"} {
			for _, selector := range []string{
				".ramen-bar:has(#pick-" + name + ":checked) .ingredient-" + name,
				".ramen-bar:has(#deck-network [data-node=\"" + name + "\"][aria-pressed=\"true\"]) .ingredient-" + name,
			} {
				if !strings.Contains(section, selector) {
					t.Errorf("missing composed state selector for %s: %s", name, selector)
				}
			}
		}

		egg := regexp.MustCompile(`(?s)(<g class="ingredient ingredient-egg"[^>]*>)(.*?)</g>`).FindStringSubmatch(page)
		if len(egg) != 3 {
			t.Fatal("missing egg ingredient group")
		}
		if strings.Contains(egg[1], "opacity") {
			t.Error("egg group must not have a translucent presentation attribute")
		}
		white := regexp.MustCompile(`<ellipse class="egg-white"[^>]*>`).FindString(egg[2])
		if !strings.Contains(white, `fill="#fff0d2"`) || strings.Contains(white, "opacity") {
			t.Errorf("egg white must be a solid opaque ellipse: %s", white)
		}
		highlight := regexp.MustCompile(`<ellipse class="egg-highlight"[^>]*>`).FindString(egg[2])
		if !strings.Contains(egg[2], `class="egg-yolk"`) || !strings.Contains(highlight, `opacity="0.8"`) {
			t.Error("egg must retain its yolk and small intentional highlight")
		}
	})

	t.Run("city lights are facade-clipped and aligned to pane grids", func(t *testing.T) {
		for marker, want := range map[string]int{
			`class="city-building `:         10,
			`<clipPath id="city-clip-`:      10,
			`clip-path="url(#city-clip-`:    10,
			`class="window-lights"`:         10,
			`class="window-light"`:          30,
			`class="ingredient ingredient-`: 4,
		} {
			if got := strings.Count(page, marker); got != want {
				t.Errorf("count of %q = %d, want %d", marker, got, want)
			}
		}
		if !strings.Contains(page, `<g class="city" clip-path="url(#ramen-window-clip)">`) ||
			!strings.Contains(page, `<g class="rain" clip-path="url(#ramen-window-clip)"`) {
			t.Error("city and rain must be clipped to the physical window glass")
		}
		for _, name := range []string{"far-a", "far-b", "far-c", "far-d", "mid-a", "mid-b", "mid-c", "mid-d", "near-a", "near-b"} {
			for _, fragment := range []string{
				`<path id="city-facade-` + name + `"`,
				`<clipPath id="city-clip-` + name + `"><use href="#city-facade-` + name + `"/></clipPath>`,
				`clip-path="url(#city-clip-` + name + `)"`,
			} {
				if !strings.Contains(page, fragment) {
					t.Errorf("missing facade/window registration for %s: %s", name, fragment)
				}
			}
		}
		for _, obsolete := range []string{
			`<g fill="#75d9e2" opacity="0.55">`,
			"M28 278V202",
			"M94 164h10v14H94z",
			"M450 26v342M28 220h844",
			"M28 338 L188 306",
		} {
			if strings.Contains(page, obsolete) {
				t.Errorf("old floating city/frame geometry remains: %q", obsolete)
			}
		}
		if !strings.Contains(page, `<path d="M450 31V363M33 220H867" stroke="#0b121c" stroke-width="7"/>`) {
			t.Error("missing slimmer physically edged window mullions")
		}
		if !strings.Contains(page, `viewBox="0 0 900 600" preserveAspectRatio="xMidYMid meet"`) {
			t.Error("counter artwork framing changed")
		}

		atoi := func(value string) int {
			t.Helper()
			n, err := strconv.Atoi(value)
			if err != nil {
				t.Fatalf("invalid SVG geometry %q: %v", value, err)
			}
			return n
		}
		type paneGrid struct {
			tileW, tileH     int
			offsetX, offsetY int
			paneW, paneH     int
		}
		patternPattern := regexp.MustCompile(`(?s)<pattern id="ramen-panes-(far|mid|near)" width="([0-9]+)" height="([0-9]+)" patternUnits="userSpaceOnUse">\s*<rect x="([0-9]+)" y="([0-9]+)" width="([0-9]+)" height="([0-9]+)"`)
		patternMatches := patternPattern.FindAllStringSubmatch(page, -1)
		if len(patternMatches) != 3 {
			t.Fatalf("pane grid patterns = %d, want 3", len(patternMatches))
		}
		grids := make(map[string]paneGrid, len(patternMatches))
		for _, match := range patternMatches {
			grids[match[1]] = paneGrid{
				tileW: atoi(match[2]), tileH: atoi(match[3]),
				offsetX: atoi(match[4]), offsetY: atoi(match[5]),
				paneW: atoi(match[6]), paneH: atoi(match[7]),
			}
		}
		lightPattern := regexp.MustCompile(`<path class="window-light" data-grid="(far|mid|near)"[^>]*d="([^"]+)"/>`)
		lightMatches := lightPattern.FindAllStringSubmatch(page, -1)
		if len(lightMatches) != 30 {
			t.Fatalf("registered window-light paths = %d, want 30", len(lightMatches))
		}
		panePattern := regexp.MustCompile(`M([0-9]+) ([0-9]+)h([0-9]+)v([0-9]+)h-([0-9]+)z`)
		paneCount := 0
		for _, light := range lightMatches {
			grid, ok := grids[light[1]]
			if !ok {
				t.Errorf("light references unknown pane grid %q", light[1])
				continue
			}
			panes := panePattern.FindAllStringSubmatch(light[2], -1)
			if len(panes) == 0 || panePattern.ReplaceAllString(light[2], "") != "" {
				t.Errorf("unregistered window-light geometry on %s grid: %s", light[1], light[2])
				continue
			}
			for _, pane := range panes {
				x, y := atoi(pane[1]), atoi(pane[2])
				w, h, back := atoi(pane[3]), atoi(pane[4]), atoi(pane[5])
				if w != grid.paneW || h != grid.paneH || back != w {
					t.Errorf("%s pane at %d,%d has size %dx%d/back %d, want %dx%d", light[1], x, y, w, h, back, grid.paneW, grid.paneH)
				}
				if (x-grid.offsetX)%grid.tileW != 0 || (y-grid.offsetY)%grid.tileH != 0 {
					t.Errorf("%s pane at %d,%d is off the %dx%d grid origin %d,%d", light[1], x, y, grid.tileW, grid.tileH, grid.offsetX, grid.offsetY)
				}
				paneCount++
			}
		}
		if paneCount != 94 {
			t.Errorf("validated lit panes = %d, want exactly 94", paneCount)
		}
		t.Logf("validated %d lit panes across 30 paths and 10 facade clips", paneCount)
	})

	t.Run("every lit pane is continuously contained by its registered facade", func(t *testing.T) {
		root := ramenCounterSVG(t, page)
		facades := make(map[string][]ramenSVGPoint)
		for _, path := range ramenSVGDescendants(root, "path") {
			id := path.attr("id")
			if strings.HasPrefix(id, "city-facade-") {
				facades[id] = ramenOrthogonalPolygon(t, path.attr("d"))
			}
		}
		if len(facades) != 10 {
			t.Errorf("parsed facades = %d, want 10", len(facades))
		}
		clips := make(map[string]string)
		for _, clip := range ramenSVGDescendants(root, "clipPath") {
			id := clip.attr("id")
			if !strings.HasPrefix(id, "city-clip-") {
				continue
			}
			uses := ramenSVGDescendants(clip, "use")
			if len(uses) != 1 || !strings.HasPrefix(uses[0].attr("href"), "#") {
				t.Errorf("%s must reference one facade with a local href", id)
				continue
			}
			clips[id] = strings.TrimPrefix(uses[0].attr("href"), "#")
		}
		if len(clips) != 10 {
			t.Errorf("registered facade clips = %d, want 10", len(clips))
		}
		var buildings []ramenSVGNode
		for _, group := range ramenSVGDescendants(root, "g") {
			if strings.HasPrefix(group.attr("class"), "city-building ") {
				buildings = append(buildings, group)
			}
		}
		if len(buildings) != 10 {
			t.Fatalf("city buildings = %d, want 10", len(buildings))
		}
		clipPattern := regexp.MustCompile(`^url\(#([^)]+)\)$`)
		panePattern := regexp.MustCompile(`M([0-9]+) ([0-9]+)h([0-9]+)v([0-9]+)h-([0-9]+)z`)
		number := func(value string) float64 {
			t.Helper()
			n, err := strconv.ParseFloat(value, 64)
			if err != nil {
				t.Fatalf("invalid pane coordinate %q: %v", value, err)
			}
			return n
		}
		total := 0
		perFacade := make(map[string]int)
		for _, building := range buildings {
			clipReference := building.attr("clip-path")
			match := clipPattern.FindStringSubmatch(clipReference)
			if len(match) != 2 {
				t.Errorf("invalid building clip reference %q", clipReference)
				continue
			}
			facadeID, ok := clips[match[1]]
			if !ok {
				t.Errorf("building references unregistered clip %q", match[1])
				continue
			}
			facade, ok := facades[facadeID]
			if !ok {
				t.Errorf("clip %q references missing facade %q", match[1], facadeID)
				continue
			}
			buildingTotal := 0
			for _, path := range ramenSVGDescendants(building, "path") {
				if path.attr("class") != "window-light" {
					continue
				}
				d := path.attr("d")
				panes := panePattern.FindAllStringSubmatch(d, -1)
				if len(panes) == 0 || panePattern.ReplaceAllString(d, "") != "" {
					t.Errorf("unregistered pane geometry in %s: %s", facadeID, d)
					continue
				}
				for _, pane := range panes {
					rect := ramenSVGRect{
						x: number(pane[1]), y: number(pane[2]),
						w: number(pane[3]), h: number(pane[4]),
					}
					if number(pane[5]) != rect.w {
						t.Errorf("%s pane at %.0f,%.0f has mismatched return width", facadeID, rect.x, rect.y)
					}
					total++
					buildingTotal++
					perFacade[facadeID]++
					if !ramenRectContainedByFacade(rect, facade) {
						t.Errorf("%s pane at %.0f,%.0f size %.0fx%.0f escapes %s via %s", facadeID, rect.x, rect.y, rect.w, rect.h, facadeID, match[1])
					}
				}
			}
			if buildingTotal == 0 {
				t.Errorf("%s has no lit panes to containment-check", facadeID)
			}
		}
		if total != 94 {
			t.Errorf("containment-checked lit panes = %d, want exactly 94", total)
		}
		if len(perFacade) != 10 {
			t.Errorf("facades with checked panes = %d, want 10", len(perFacade))
		}
		names := make([]string, 0, len(perFacade))
		for name := range perFacade {
			names = append(names, name)
		}
		sort.Strings(names)
		counts := make([]string, 0, len(names))
		for _, name := range names {
			counts = append(counts, fmt.Sprintf("%s=%d", name, perFacade[name]))
		}
		t.Logf("continuous containment checked %d panes across %d facades: %s", total, len(perFacade), strings.Join(counts, ", "))
	})
}

func TestRamenEggRimGeometryRegression(t *testing.T) {
	s, _ := buildReal(t)
	page := read(t, filepath.Join(s.outDir, "ramen", "index.html"))
	css := read(t, filepath.Join(s.outDir, "ramen", "style.css"))
	root := ramenCounterSVG(t, page)

	var bowl ramenSVGNode
	for _, group := range ramenSVGDescendants(root, "g") {
		if group.attr("class") == "bowl" {
			bowl = group
		}
	}
	if bowl.XMLName.Local == "" {
		t.Fatal("missing bowl group")
	}
	brothIndex, noodlesIndex, eggIndex, rimIndex := -1, -1, -1, -1
	var brothGroup, eggGroup, rim ramenSVGNode
	for i, child := range bowl.Children {
		switch child.attr("class") {
		case "ingredient ingredient-broth":
			brothIndex, brothGroup = i, child
		case "ingredient ingredient-noodles":
			noodlesIndex = i
		case "ingredient ingredient-egg":
			eggIndex, eggGroup = i, child
		}
		if child.XMLName.Local == "ellipse" && child.attr("fill") == "none" && child.attr("stroke") == "#f37a68" {
			rimIndex, rim = i, child
		}
	}
	if brothIndex < 0 || noodlesIndex < 0 || eggIndex < 0 || rimIndex < 0 {
		t.Fatalf("missing bowl paint-order nodes: broth=%d noodles=%d egg=%d rim=%d", brothIndex, noodlesIndex, eggIndex, rimIndex)
	}
	if brothIndex >= noodlesIndex || noodlesIndex >= eggIndex {
		t.Errorf("egg must paint after broth and noodles so their lines cannot cover its white: broth=%d noodles=%d egg=%d", brothIndex, noodlesIndex, eggIndex)
	}

	var white, yolk, brothSurface ramenSVGNode
	for _, ellipse := range ramenSVGDescendants(eggGroup, "ellipse") {
		switch ellipse.attr("class") {
		case "egg-white":
			white = ellipse
		case "egg-yolk":
			yolk = ellipse
		}
	}
	for _, ellipse := range ramenSVGDescendants(brothGroup, "ellipse") {
		if ellipse.attr("fill") == "#c8754c" {
			brothSurface = ellipse
		}
	}
	if white.XMLName.Local == "" || yolk.XMLName.Local == "" || brothSurface.XMLName.Local == "" {
		t.Fatal("missing egg white, yolk, or inner broth surface")
	}
	parseFloat := func(value string) float64 {
		t.Helper()
		n, err := strconv.ParseFloat(value, 64)
		if err != nil {
			t.Fatalf("invalid SVG number %q: %v", value, err)
		}
		return n
	}
	attribute := func(node ramenSVGNode, name string) float64 {
		return parseFloat(node.attr(name))
	}
	transformPattern := regexp.MustCompile(`^translate\((-?(?:\d+(?:\.\d+)?|\.\d+)) (-?(?:\d+(?:\.\d+)?|\.\d+))\) rotate\((-?(?:\d+(?:\.\d+)?|\.\d+))\)$`)
	transform := transformPattern.FindStringSubmatch(eggGroup.attr("transform"))
	if len(transform) != 4 {
		t.Fatalf("unsupported egg transform %q", eggGroup.attr("transform"))
	}
	translateX, translateY := parseFloat(transform[1]), parseFloat(transform[2])
	angle := parseFloat(transform[3]) * math.Pi / 180
	cosAngle, sinAngle := math.Cos(angle), math.Sin(angle)
	transformPoint := func(x, y float64) (float64, float64) {
		return translateX + x*cosAngle - y*sinAngle, translateY + x*sinAngle + y*cosAngle
	}
	whiteX, whiteY := transformPoint(attribute(white, "cx"), attribute(white, "cy"))
	yolkX, yolkY := transformPoint(attribute(yolk, "cx"), attribute(yolk, "cy"))
	rx, ry := attribute(white, "rx"), attribute(white, "ry")
	extentX := math.Sqrt(math.Pow(rx*cosAngle, 2) + math.Pow(ry*sinAngle, 2))
	extentY := math.Sqrt(math.Pow(rx*sinAngle, 2) + math.Pow(ry*cosAngle, 2))

	// Subtract the full stroke width, twice the actual half-stroke inset. If
	// every corner of the rotated ellipse's bounding box is inside this smaller
	// convex ellipse, the complete white is conservatively clear of the rim.
	rimX, rimY := attribute(rim, "cx"), attribute(rim, "cy")
	innerRX := attribute(rim, "rx") - attribute(rim, "stroke-width")
	innerRY := attribute(rim, "ry") - attribute(rim, "stroke-width")
	if innerRX <= 0 || innerRY <= 0 {
		t.Fatal("rim stroke consumes the entire conservative inner ellipse")
	}
	worstRimMetric := 0.0
	for _, corner := range [][2]float64{
		{whiteX - extentX, whiteY - extentY},
		{whiteX + extentX, whiteY - extentY},
		{whiteX - extentX, whiteY + extentY},
		{whiteX + extentX, whiteY + extentY},
	} {
		metric := math.Pow((corner[0]-rimX)/innerRX, 2) + math.Pow((corner[1]-rimY)/innerRY, 2)
		worstRimMetric = math.Max(worstRimMetric, metric)
	}
	rimAfterEgg := rimIndex > eggIndex
	if rimAfterEgg && worstRimMetric >= 1 {
		t.Errorf("rim paints after egg and can cut its white: conservative rim metric %.4f, want < 1", worstRimMetric)
	}
	brothMetric := math.Pow((yolkX-attribute(brothSurface, "cx"))/attribute(brothSurface, "rx"), 2) +
		math.Pow((yolkY-attribute(brothSurface, "cy"))/attribute(brothSurface, "ry"), 2)
	if brothMetric >= 1 {
		t.Errorf("egg yolk center is outside the broth surface: metric %.4f, want < 1", brothMetric)
	}

	sectionStart := strings.Index(css, "/* Radio inspection dims color, never alpha;")
	if sectionStart < 0 {
		t.Fatal("missing ingredient state CSS")
	}
	sectionEnd := strings.Index(css[sectionStart:], "/* The deck is the second object")
	if sectionEnd < 0 {
		t.Fatal("unterminated ingredient state CSS")
	}
	stateCSS := css[sectionStart : sectionStart+sectionEnd]
	if strings.Contains(stateCSS, "transform:") {
		t.Error("radio/patch states must not change the validated egg geometry")
	}
	for _, name := range []string{"broth", "noodles", "egg", "scallions"} {
		for _, selector := range []string{
			".ramen-bar:has(#pick-" + name + ":checked) .ingredient-" + name,
			".ramen-bar:has(#deck-network [data-node=\"" + name + "\"][aria-pressed=\"true\"]) .ingredient-" + name,
		} {
			if !strings.Contains(stateCSS, selector) {
				t.Errorf("missing shared-geometry state selector %q", selector)
			}
		}
	}
	t.Logf("egg white center=(%.2f,%.2f), broth metric=%.4f, conservative rim metric=%.4f, rim after egg=%t; checked shared geometry for 4 radio and 4 patch states", whiteX, whiteY, brothMetric, worstRimMetric, rimAfterEgg)
}

type ramenEllipse struct {
	cx, cy, rx, ry, angle float64
}

type ramenEllipseMeasurement struct {
	maxMetric   float64
	distance    float64
	contained   bool
	sourcePoint ramenSVGPoint
	targetPoint ramenSVGPoint
}

func ramenEllipsePoint(e ramenEllipse, t float64) ramenSVGPoint {
	x, y := e.rx*math.Cos(t), e.ry*math.Sin(t)
	cosAngle, sinAngle := math.Cos(e.angle), math.Sin(e.angle)
	return ramenSVGPoint{x: e.cx + x*cosAngle - y*sinAngle, y: e.cy + x*sinAngle + y*cosAngle}
}

func ramenEllipseMetric(e ramenEllipse, p ramenSVGPoint) float64 {
	dx, dy := p.x-e.cx, p.y-e.cy
	cosAngle, sinAngle := math.Cos(e.angle), math.Sin(e.angle)
	x, y := dx*cosAngle+dy*sinAngle, -dx*sinAngle+dy*cosAngle
	return math.Pow(x/e.rx, 2) + math.Pow(y/e.ry, 2)
}

func ramenMeasureEllipses(source, target ramenEllipse) ramenEllipseMeasurement {
	// Directly sample both rotated boundaries. This is deliberately not a
	// bounding-box or center-point proxy.
	const sourceSteps, targetSteps = 2048, 720
	sourcePoints := make([]ramenSVGPoint, sourceSteps)
	targetPoints := make([]ramenSVGPoint, targetSteps)
	maxMetric := 0.0
	for i := range sourcePoints {
		t := 2 * math.Pi * float64(i) / sourceSteps
		sourcePoints[i] = ramenEllipsePoint(source, t)
		maxMetric = math.Max(maxMetric, ramenEllipseMetric(target, sourcePoints[i]))
	}
	for i := range targetPoints {
		t := 2 * math.Pi * float64(i) / targetSteps
		targetPoints[i] = ramenEllipsePoint(target, t)
	}
	minDistanceSquared := math.Inf(1)
	measurement := ramenEllipseMeasurement{maxMetric: maxMetric, contained: maxMetric < 1}
	for _, sourcePoint := range sourcePoints {
		for _, targetPoint := range targetPoints {
			dx, dy := sourcePoint.x-targetPoint.x, sourcePoint.y-targetPoint.y
			distanceSquared := dx*dx + dy*dy
			if distanceSquared < minDistanceSquared {
				minDistanceSquared = distanceSquared
				measurement.sourcePoint, measurement.targetPoint = sourcePoint, targetPoint
			}
		}
	}
	measurement.distance = math.Sqrt(minDistanceSquared)
	return measurement
}

func (m ramenEllipseMeasurement) signedClearance(inset float64) float64 {
	if m.contained {
		return m.distance - inset
	}
	return -m.distance - inset
}

type ramenEggSegment struct {
	name, marker string
	a, b         ramenSVGPoint
	halfStroke   float64
}

type ramenEggSegmentMeasurement struct {
	distance, clearance float64
	overlap             bool
}

func ramenPointSegmentDistance(p, a, b ramenSVGPoint) (float64, ramenSVGPoint) {
	dx, dy := b.x-a.x, b.y-a.y
	lengthSquared := dx*dx + dy*dy
	projection := 0.0
	if lengthSquared > 0 {
		projection = ((p.x-a.x)*dx + (p.y-a.y)*dy) / lengthSquared
		projection = math.Max(0, math.Min(1, projection))
	}
	closest := ramenSVGPoint{x: a.x + projection*dx, y: a.y + projection*dy}
	return math.Hypot(p.x-closest.x, p.y-closest.y), closest
}

func ramenMeasureEggSegment(source ramenEllipse, segment ramenEggSegment) ramenEggSegmentMeasurement {
	const steps = 2048
	minDistance := math.Inf(1)
	for i := 0; i < steps; i++ {
		point := ramenEllipsePoint(source, 2*math.Pi*float64(i)/steps)
		distance, _ := ramenPointSegmentDistance(point, segment.a, segment.b)
		minDistance = math.Min(minDistance, distance)
	}
	endpointInside := ramenEllipseMetric(source, segment.a) < 1 || ramenEllipseMetric(source, segment.b) < 1
	overlap := endpointInside || minDistance < 0.0001
	clearance := minDistance - segment.halfStroke
	if overlap {
		clearance = -minDistance - segment.halfStroke
	}
	return ramenEggSegmentMeasurement{distance: minDistance, clearance: clearance, overlap: overlap}
}

type ramenNamedEllipse struct {
	name, marker string
	ellipse      ramenEllipse
	halfStroke   float64
}

func TestRamenEggPlacementGeometryRegression(t *testing.T) {
	s, _ := buildReal(t)
	page := read(t, filepath.Join(s.outDir, "ramen", "index.html"))
	css := read(t, filepath.Join(s.outDir, "ramen", "style.css"))
	parseFloat := func(value string) float64 {
		t.Helper()
		n, err := strconv.ParseFloat(value, 64)
		if err != nil {
			t.Fatalf("invalid egg geometry number %q: %v", value, err)
		}
		return n
	}
	transformPattern := regexp.MustCompile(`<g class="ingredient ingredient-egg" transform="translate\((-?[0-9.]+) (-?[0-9.]+)\) rotate\((-?[0-9.]+)\)">`)
	transform := transformPattern.FindStringSubmatch(page)
	if len(transform) != 4 {
		t.Fatal("missing parseable egg transform")
	}
	sourceX, sourceY, sourceAngle := parseFloat(transform[1]), parseFloat(transform[2]), parseFloat(transform[3])
	if sourceX != 280 || sourceY != 214 || sourceAngle != -12 {
		t.Errorf("source egg transform = translate(%v %v) rotate(%v), want translate(280 214) rotate(-12)", sourceX, sourceY, sourceAngle)
	}

	outerBroth := ramenEllipse{cx: 300, cy: 218, rx: 182, ry: 45}
	innerBroth := ramenEllipse{cx: 300, cy: 214, rx: 168, ry: 36}
	rim := ramenEllipse{cx: 300, cy: 220, rx: 210, ry: 62}
	rimMarker := `<ellipse cx="300" cy="220" rx="210" ry="62" fill="none" stroke="#f37a68" stroke-width="8"/>`
	for _, marker := range []string{
		`<ellipse cx="300" cy="218" rx="182" ry="45" fill="#a9533d"/>`,
		`<ellipse cx="300" cy="214" rx="168" ry="36" fill="#c8754c"/>`,
		rimMarker,
		`<ellipse class="egg-white" cx="0" cy="0" rx="48" ry="31" fill="#fff0d2"/>`,
		`<ellipse class="egg-yolk" cx="0" cy="0" rx="25" ry="19" fill="#ffbd45"/>`,
	} {
		if !strings.Contains(page, marker) {
			t.Errorf("egg geometry fixture does not match source: %s", marker)
		}
	}
	orderedMarkers := []string{
		`<g class="ingredient ingredient-broth"`,
		`<g class="ingredient ingredient-noodles"`,
		`<g class="ingredient ingredient-egg"`,
		`<g class="ingredient ingredient-scallions"`,
		rimMarker,
		`<g class="chopsticks"`,
	}
	previous := -1
	for _, marker := range orderedMarkers {
		index := strings.Index(page, marker)
		if index < 0 {
			t.Fatalf("missing paint-order marker %s", marker)
		}
		if index <= previous {
			t.Errorf("paint-order marker %s is out of order", marker)
		}
		previous = index
	}

	laterEllipses := []ramenNamedEllipse{
		{name: "scallion-1", marker: `<ellipse cx="398" cy="198" rx="14" ry="8" transform="rotate(18 398 198)"/>`, ellipse: ramenEllipse{cx: 398, cy: 198, rx: 14, ry: 8, angle: 18 * math.Pi / 180}, halfStroke: 3.5},
		{name: "scallion-2", marker: `<ellipse cx="430" cy="220" rx="14" ry="8" transform="rotate(-20 430 220)"/>`, ellipse: ramenEllipse{cx: 430, cy: 220, rx: 14, ry: 8, angle: -20 * math.Pi / 180}, halfStroke: 3.5},
		{name: "scallion-3", marker: `<ellipse cx="382" cy="232" rx="14" ry="8" transform="rotate(28 382 232)"/>`, ellipse: ramenEllipse{cx: 382, cy: 232, rx: 14, ry: 8, angle: 28 * math.Pi / 180}, halfStroke: 3.5},
		{name: "scallion-4", marker: `<ellipse cx="452" cy="194" rx="12" ry="7" transform="rotate(-12 452 194)"/>`, ellipse: ramenEllipse{cx: 452, cy: 194, rx: 12, ry: 7, angle: -12 * math.Pi / 180}, halfStroke: 3.5},
	}
	laterSegments := []ramenEggSegment{
		{name: "scallion-path-1", marker: `M404 242l20-12`, a: ramenSVGPoint{x: 404, y: 242}, b: ramenSVGPoint{x: 424, y: 230}, halfStroke: 3.5},
		{name: "scallion-path-2", marker: `M440 238l18-14`, a: ramenSVGPoint{x: 440, y: 238}, b: ramenSVGPoint{x: 458, y: 224}, halfStroke: 3.5},
		{name: "chopstick-1", marker: `<path d="M356 188L664 22" stroke="#3b2025" stroke-width="15"/>`, a: ramenSVGPoint{x: 356, y: 188}, b: ramenSVGPoint{x: 664, y: 22}, halfStroke: 7.5},
		{name: "chopstick-2", marker: `<path d="M376 204L684 38" stroke="#3b2025" stroke-width="15"/>`, a: ramenSVGPoint{x: 376, y: 204}, b: ramenSVGPoint{x: 684, y: 38}, halfStroke: 7.5},
		{name: "chopstick-tip-1", marker: `M646 30l28-12`, a: ramenSVGPoint{x: 646, y: 30}, b: ramenSVGPoint{x: 674, y: 18}, halfStroke: 1.5},
		{name: "chopstick-tip-2", marker: `M666 46l28-12`, a: ramenSVGPoint{x: 666, y: 46}, b: ramenSVGPoint{x: 694, y: 34}, halfStroke: 1.5},
	}
	for _, fixture := range laterEllipses {
		if !strings.Contains(page, fixture.marker) {
			t.Errorf("later ellipse fixture does not match source: %s", fixture.marker)
		}
	}
	for _, fixture := range laterSegments {
		if !strings.Contains(page, fixture.marker) {
			t.Errorf("later segment fixture does not match source: %s", fixture.marker)
		}
	}

	type expectation struct {
		name                                string
		x, y                                float64
		outerMetric, innerWhiteMetric       float64
		innerYolkMetric, rimMetric          float64
		outerContained, innerWhiteContained bool
		innerYolkContained, rimContained    bool
		outerDistance, innerWhiteDistance   float64
		innerYolkDistance, rimDistance      float64
		laterName                           string
		laterClearance                      float64
	}
	cases := []expectation{
		{name: "old", x: 218, y: 174, outerMetric: 3.01898541, innerWhiteMetric: 4.19131990, innerYolkMetric: 2.94108711, rimMetric: 1.71222063, laterName: "chopstick-1", laterClearance: 84.839586},
		{name: "current", x: 260, y: 206, outerMetric: 0.98570754, innerWhiteMetric: 1.26783755, innerYolkMetric: 0.62682457, rimMetric: 0.57443353, outerContained: true, innerYolkContained: true, rimContained: true, outerDistance: 0.32846544, innerYolkDistance: 7.75820731, rimDistance: 15.28247369, laterName: "chopstick-1", laterClearance: 42.184299},
		{name: "final", x: 280, y: 214, outerMetric: 0.64172732, innerWhiteMetric: 0.81829250, innerYolkMetric: 0.30721560, rimMetric: 0.37764825, outerContained: true, innerWhiteContained: true, innerYolkContained: true, rimContained: true, outerDistance: 8.97782462, innerWhiteDistance: 3.50012359, innerYolkDistance: 16.34764300, rimDistance: 23.97144858, laterName: "chopstick-1", laterClearance: 25.131475},
	}
	results := make(map[string]map[string]ramenEllipseMeasurement)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			angle := -12 * math.Pi / 180
			white := ramenEllipse{cx: tc.x, cy: tc.y, rx: 48, ry: 31, angle: angle}
			yolk := ramenEllipse{cx: tc.x, cy: tc.y, rx: 25, ry: 19, angle: angle}
			outer := ramenMeasureEllipses(white, outerBroth)
			innerWhite := ramenMeasureEllipses(white, innerBroth)
			innerYolk := ramenMeasureEllipses(yolk, innerBroth)
			rimMeasurement := ramenMeasureEllipses(white, rim)
			results[tc.name] = map[string]ramenEllipseMeasurement{"outer": outer, "innerWhite": innerWhite, "innerYolk": innerYolk, "rim": rimMeasurement}
			checks := []struct {
				name          string
				measurement   ramenEllipseMeasurement
				wantMetric    float64
				wantContained bool
				wantDistance  float64
			}{
				{name: "outer broth", measurement: outer, wantMetric: tc.outerMetric, wantContained: tc.outerContained, wantDistance: tc.outerDistance},
				{name: "inner broth white", measurement: innerWhite, wantMetric: tc.innerWhiteMetric, wantContained: tc.innerWhiteContained, wantDistance: tc.innerWhiteDistance},
				{name: "inner broth yolk", measurement: innerYolk, wantMetric: tc.innerYolkMetric, wantContained: tc.innerYolkContained, wantDistance: tc.innerYolkDistance},
				{name: "rim", measurement: rimMeasurement, wantMetric: tc.rimMetric, wantContained: tc.rimContained, wantDistance: tc.rimDistance},
			}
			for _, check := range checks {
				if math.Abs(check.measurement.maxMetric-check.wantMetric) > 0.0005 {
					t.Errorf("%s metric = %.8f, want %.8f", check.name, check.measurement.maxMetric, check.wantMetric)
				}
				if check.measurement.contained != check.wantContained {
					t.Errorf("%s contained = %t, want %t (metric %.8f)", check.name, check.measurement.contained, check.wantContained, check.measurement.maxMetric)
				}
				if check.wantContained && math.Abs(check.measurement.distance-check.wantDistance) > 0.02 {
					t.Errorf("%s direct boundary distance = %.6f, want %.6f", check.name, check.measurement.distance, check.wantDistance)
				}
			}

			closestName, closestClearance := "", math.Inf(1)
			for _, fixture := range laterEllipses {
				measurement := ramenMeasureEllipses(white, fixture.ellipse)
				centerOverlap := ramenEllipseMetric(white, ramenSVGPoint{x: fixture.ellipse.cx, y: fixture.ellipse.cy}) < 1 ||
					ramenEllipseMetric(fixture.ellipse, ramenSVGPoint{x: white.cx, y: white.cy}) < 1
				overlap := centerOverlap || measurement.distance < 0.0001
				clearance := measurement.distance - fixture.halfStroke
				if overlap {
					clearance = -measurement.distance - fixture.halfStroke
					t.Errorf("%s overlaps later %s", tc.name, fixture.name)
				}
				if clearance < closestClearance {
					closestName, closestClearance = fixture.name, clearance
				}
			}
			for _, fixture := range laterSegments {
				measurement := ramenMeasureEggSegment(white, fixture)
				if measurement.overlap {
					t.Errorf("%s overlaps later %s", tc.name, fixture.name)
				}
				if measurement.clearance < closestClearance {
					closestName, closestClearance = fixture.name, measurement.clearance
				}
			}
			if closestName != tc.laterName || math.Abs(closestClearance-tc.laterClearance) > 0.05 {
				t.Errorf("closest later art = %s %.6f, want %s %.6f", closestName, closestClearance, tc.laterName, tc.laterClearance)
			}
			rimStrokeClearance := rimMeasurement.signedClearance(4)
			t.Logf("translate(%v %v): outer metric %.8f clearance %.6f; inner-white metric %.8f clearance %.6f; inner-yolk metric %.8f clearance %.6f; rim metric %.8f center %.6f stroke %.6f; closest later %s %.6f",
				tc.x, tc.y, outer.maxMetric, outer.signedClearance(0), innerWhite.maxMetric, innerWhite.signedClearance(0), innerYolk.maxMetric, innerYolk.signedClearance(0), rimMeasurement.maxMetric, rimMeasurement.distance, rimStrokeClearance, closestName, closestClearance)
			if tc.name == "current" && (outer.distance >= 4 || rimStrokeClearance <= 4) {
				t.Error("current placement should retain its rim fix but have less than 4 units outer-broth clearance")
			}
			if tc.name == "final" {
				if outer.distance < 4 || innerWhite.distance < 2 || innerYolk.distance < 4 || rimStrokeClearance < 8 || closestClearance < 4 {
					t.Errorf("final placement lacks comfortable clearances: outer %.6f inner-white %.6f inner-yolk %.6f rim-stroke %.6f later %.6f", outer.distance, innerWhite.distance, innerYolk.distance, rimStrokeClearance, closestClearance)
				}
				if tc.x >= 300 {
					t.Error("final egg should remain left of the bowl center")
				}
				t.Logf("final closest outer points: egg (%.3f,%.3f), broth (%.3f,%.3f); rim points: egg (%.3f,%.3f), rim (%.3f,%.3f)",
					outer.sourcePoint.x, outer.sourcePoint.y, outer.targetPoint.x, outer.targetPoint.y,
					rimMeasurement.sourcePoint.x, rimMeasurement.sourcePoint.y, rimMeasurement.targetPoint.x, rimMeasurement.targetPoint.y)
			}
		})
	}
	finalOuter := results["final"]["outer"]
	currentOuter := results["current"]["outer"]
	finalRim := results["final"]["rim"]
	currentRim := results["current"]["rim"]
	finalYolk := results["final"]["innerYolk"]
	currentYolk := results["current"]["innerYolk"]
	if finalOuter.distance <= currentOuter.distance+4 {
		t.Error("final transform does not improve outer-broth clearance by at least 4 units")
	}
	if finalRim.distance <= currentRim.distance+4 {
		t.Error("final transform does not improve actual rim-centerline clearance by at least 4 units")
	}
	if finalYolk.distance <= currentYolk.distance+4 {
		t.Error("final transform does not improve whole-yolk inner-broth clearance by at least 4 units")
	}

	sectionStart := strings.Index(css, "/* Radio inspection dims color, never alpha;")
	if sectionStart < 0 {
		t.Fatal("missing ingredient state CSS")
	}
	sectionEnd := strings.Index(css[sectionStart:], "/* The deck is the second object")
	if sectionEnd < 0 {
		t.Fatal("unterminated ingredient state CSS")
	}
	stateCSS := css[sectionStart : sectionStart+sectionEnd]
	if strings.Contains(stateCSS, "transform:") {
		t.Error("radio/patch states must not change the validated egg geometry")
	}
	for _, name := range []string{"broth", "noodles", "egg", "scallions"} {
		for _, selector := range []string{
			".ramen-bar:has(#pick-" + name + ":checked) .ingredient-" + name,
			".ramen-bar:has(#deck-network [data-node=\"" + name + "\"][aria-pressed=\"true\"]) .ingredient-" + name,
		} {
			if !strings.Contains(stateCSS, selector) {
				t.Errorf("missing shared-geometry state selector %q", selector)
			}
		}
	}
}

func TestRamenCaptionArtworkSeparation(t *testing.T) {
	s, _ := buildReal(t)
	page := read(t, filepath.Join(s.outDir, "ramen", "index.html"))
	css := read(t, filepath.Join(s.outDir, "ramen", "style.css"))
	content := read(t, "content.yaml")
	if strings.Contains(content, "BROTH ON THE COUNTER.") {
		t.Error("decorative note removal must not remove required content.yaml text")
	}
	if strings.Contains(page, "scene-note") || strings.Contains(css, ".scene-note") || strings.Contains(page, "BROTH ON THE COUNTER.") {
		t.Error("decorative bottom note and its overlay styling must be removed")
	}
	if got := strings.Count(page, `<p class="scene-caption">AFTER HOURS <span>/</span> RAIN ON THE GLASS</p>`); got != 1 {
		t.Errorf("server-rendered scene caption count = %d, want 1", got)
	}
	start := strings.Index(page, `<div class="scene-art">`)
	if start < 0 {
		t.Fatal("missing scene-art container")
	}
	end := strings.Index(page[start:], "</div>")
	if end < 0 {
		t.Fatal("unterminated scene-art container")
	}
	art := page[start : start+end]
	caption := strings.Index(art, `<p class="scene-caption">`)
	svg := strings.Index(art, `<svg class="counter-illustration"`)
	if caption < 0 || svg < 0 || caption >= svg {
		t.Error("scene caption must be in normal flow before the artwork, not over it")
	}
	afterSVG := strings.Index(art, "</svg>")
	if afterSVG < 0 || strings.Contains(art[afterSVG+len("</svg>"):], "<p ") {
		t.Error("no HTML caption may follow the SVG as an overlay candidate")
	}
	ruleStart := strings.Index(css, ".ramen-bar .scene-caption {")
	if ruleStart < 0 {
		t.Fatal("missing normal-flow scene caption rule")
	}
	ruleEnd := strings.Index(css[ruleStart:], "}")
	if ruleEnd < 0 {
		t.Fatal("unterminated scene caption rule")
	}
	rule := css[ruleStart : ruleStart+ruleEnd]
	for _, fragment := range []string{"margin: 0 18px 8px", "font-size: 9px", "line-height: 1.4"} {
		if !strings.Contains(rule, fragment) {
			t.Errorf("normal-flow caption lacks %q", fragment)
		}
	}
	for _, rejected := range []string{"position:", "top:", "bottom:", "z-index:", "pointer-events: none"} {
		if strings.Contains(rule, rejected) {
			t.Errorf("caption can still overlay artwork through %q", rejected)
		}
	}
	for _, fragment := range []string{
		`transform="translate(280 214) rotate(-12)"`,
		`>一番</text>`,
		`<path id="city-facade-near-a" d="M32 360V292h48v-24h68v92Z"/>`,
		`<ellipse cx="300" cy="414" rx="224" ry="24" fill="#05080d" opacity="0.65"/>`,
		`<path d="M0 570h900" stroke="#070b11" stroke-width="30"/>`,
	} {
		if !strings.Contains(page, fragment) {
			t.Errorf("caption fix changed protected bowl/background geometry: missing %s", fragment)
		}
	}
	t.Log("caption occupies a normal-flow line box before the SVG; no bottom note or absolute caption can cover the bowl or 一番 at any viewport width")
}

func TestRamenPatchPuzzleContract(t *testing.T) {
	s, _ := buildReal(t)
	page := read(t, filepath.Join(s.outDir, "ramen", "index.html"))
	deck := read(t, filepath.Join(s.outDir, "ramen", "deck.js"))
	combined := strings.ToLower(page + deck)
	for _, obsolete := range []string{
		`id="deck-form"`, `id="deck-code"`, `id="deck-hint"`, "handshake", "aria-current",
		"order 04", "sector 04", "<noscript",
	} {
		if strings.Contains(combined, obsolete) {
			t.Errorf("obsolete puzzle/no-JS pattern remains: %q", obsolete)
		}
	}
	for _, fragment := range []string{
		"Poke around. Failed patches name missing uplinks and never reset progress.",
		"BOWL ROUTE // 0/4 · HOUSE UNKNOWN · REMOTE LOCKED",
		`id="deck-response" class="deck-response" role="status" aria-live="polite" aria-atomic="true"`,
	} {
		if !strings.Contains(page, fragment) {
			t.Errorf("missing server-rendered puzzle contract %q", fragment)
		}
	}
	readoutTag := regexp.MustCompile(`<p id="deck-readout"[^>]*>`).FindString(page)
	if readoutTag == "" || strings.Contains(readoutTag, "aria-live") || strings.Contains(readoutTag, `role="status"`) {
		t.Error("persistent readout must not become a second live region")
	}
	for _, fragment := range []string{
		"SHOP NET // seven nodes detected. Patch ingredients by uplink; find ichiban to authorize remote.",
		"418 I'm a teapot // tea dispenser: coffee request refused.",
		"424 Failed Dependency // ",
		"409 Conflict // ",
		"503 Service Unavailable // remote host: house node unknown. Find ichiban; bowl route ",
		"503 Service Unavailable // remote host: bowl route incomplete (",
		"200 OK // broth patched in. Base layer online.",
		"200 OK // noodles patched in. Stream online.",
		"200 OK // egg patched in. Topping online.",
		"200 OK // scallions patched in. Garnish online. Bowl complete (4/4).",
		"200 OK // remote host reached through the house bowl. You unlocked the cyberdeck. Follow the open tunnel to say hi to a friend.",
		"BOWL ROUTE // 4/4 · HOUSE FOUND · REMOTE OPEN · TUNNEL OPEN",
		" Remote READY",
		" Remote locked",
		"wasReady !== isReady",
		"result.message + readinessAnnouncement",
	} {
		if !strings.Contains(deck, fragment) {
			t.Errorf("missing puzzle response/state copy %q", fragment)
		}
	}
	for _, networkAPI := range []string{"fetch(", "XMLHttpRequest", "WebSocket", "sendBeacon"} {
		if strings.Contains(deck, networkAPI) {
			t.Errorf("puzzle must remain local; found %q", networkAPI)
		}
	}
	if got := strings.Count(deck, `deck.setAttribute("data-solved", "true")`); got != 1 {
		t.Errorf("successful data-solved assignment count = %d, want 1", got)
	}
	reveal := strings.Index(deck, `deck.setAttribute("data-solved", "true")`)
	unhide := strings.LastIndex(deck, "friendLink.hidden = false")
	focus := strings.Index(deck, "friendLink.focus()")
	lock := strings.Index(deck, "routeButton.disabled = true")
	if reveal < 0 || unhide < reveal || focus < unhide || lock < focus {
		t.Error("final reveal must precede focus transfer, which must precede route locking")
	}
}

func TestRamenGalleryMetadataAndRoutesRemainStable(t *testing.T) {
	s, _ := buildReal(t)
	catalog := read(t, filepath.Join("themes", "_gallery.yaml"))
	for _, fragment := range []string{
		"theme: ticket-machine, name: Noodle Queue Service, about: Orders are printed in order. Noodles are eventually consistent.",
		"theme: ramen, name: Elastic Noodle Gateway, about: One gateway for every order. Noodles stretch to meet demand.",
	} {
		if !strings.Contains(catalog, fragment) {
			t.Errorf("gallery metadata changed: missing %q", fragment)
		}
	}
	for _, route := range []string{"ramen", "ticket-machine"} {
		page := read(t, filepath.Join(s.outDir, route, "index.html"))
		if !strings.Contains(page, `data-shuffle`) {
			t.Errorf("/%s/ lost its shuffle fallback", route)
		}
	}
}
