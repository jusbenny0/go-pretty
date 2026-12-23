package main

import (
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

const l, r = "‪", "‫"

var modes = map[string]table.SortMode{"Asc": table.Asc, "AscAN": table.AscAlphaNumeric, "AscN": table.AscNumeric, "AscNA": table.AscNumericAlpha,
	"Dsc": table.Dsc, "DscAN": table.DscAlphaNumeric, "DscN": table.DscNumeric, "DscNA": table.DscNumericAlpha}
var modeNames = []string{"Asc", "AscAN", "AscN", "AscNA", "Dsc", "DscAN", "DscN", "DscNA"}
var idRe = regexp.MustCompile(`id(\d+)`)

var sets = map[string][]interface{}{
	"plain":  {3000, 200, 10000, "n/a", -5, "", 1.5, "abc", "Abc", "ABC", "NaN", "1e3", 200, "9007199254740993", "9007199254740992", nil},
	"multi":  {"b\nx", "b\na", "10\n2", "9", "", "a\nz", 7},
	"marker": {l + "b", "a", r + "c", l + l + "a", r, l, "", l + "12", r + "3", 4, "z"},
}

type opt struct {
	name               string
	transform, color   bool
	hide, merge, sep   bool
	short, custom, ign bool
	suppress           bool
}

var opts = []opt{{name: "none"}, {name: "ignorecase", ign: true}, {name: "custom", custom: true}, {name: "transform", transform: true},
	{name: "color", transform: true, color: true}, {name: "hide", hide: true}, {name: "merge", merge: true}, {name: "sep", sep: true},
	{name: "short", short: true}, {name: "suppress", suppress: true}}

func build(set []interface{}, o opt, dir text.Direction, order []int, sb []table.SortBy) table.Writer {
	tw := table.NewWriter()
	tw.AppendHeader(table.Row{"ID", "K", "V"})
	if order == nil {
		for i := range set {
			order = append(order, i)
		}
	}
	for _, i := range order {
		row := table.Row{fmt.Sprintf("id%d", i), i % 3, set[i]}
		if o.short && i%4 == 1 {
			row = row[:2]
		}
		tw.AppendRow(row)
		if o.sep && i%3 == 0 {
			tw.AppendSeparator()
		}
	}
	vc := table.ColumnConfig{Name: "V", Hidden: o.hide, AutoMerge: o.merge}
	if o.transform {
		vc.TransformerHeader = func(v interface{}) string { return fmt.Sprintf("%v ($)", v) }
		vc.Transformer = func(v interface{}) string {
			if o.color {
				return text.FgRed.Sprint(v)
			}
			return fmt.Sprint(v)
		}
	}
	tw.SetColumnConfigs([]table.ColumnConfig{vc, {Name: "K", AutoMerge: o.merge}})
	if o.suppress {
		tw.SuppressEmptyColumns()
	}
	tw.Style().Format.Direction = dir
	tw.SortBy(sb)
	return tw
}

func ids(s string) (res []int) {
	for _, m := range idRe.FindAllStringSubmatch(s, -1) {
		n, _ := strconv.Atoi(m[1])
		res = append(res, n)
	}
	return
}

func strip(s string) string { return strings.NewReplacer(l, "", r, "").Replace(s) }

func main() {
	f, _ := os.Create(os.Args[1])
	defer f.Close()
	total, orderBad, presortBad, markerBad, stripBad := map[string]int{}, map[string]int{}, 0, 0, 0
	customSeen := 0
	custom := func(a, b string) int {
		if strings.HasPrefix(a, l) || strings.HasPrefix(b, l) || strings.HasPrefix(a, r) || strings.HasPrefix(b, r) {
			customSeen++
		}
		return strings.Compare(a, b)
	}
	keys := []string{"number", "name", "rendered", "multikey"}
	for _, sn := range []string{"plain", "multi", "marker"} {
		set := sets[sn]
		for seed := 0; seed < 4; seed++ {
			rnd := rand.New(rand.NewSource(int64(seed)))
			rnd.Shuffle(len(set), func(i, j int) { set[i], set[j] = set[j], set[i] })
			for _, o := range opts {
				for _, mn := range modeNames {
					for _, k := range keys {
						s := table.SortBy{Mode: modes[mn], IgnoreCase: o.ign}
						if o.custom && sn != "marker" {
							s.CustomLess = custom
						}
						switch k {
						case "number", "multikey":
							s.Number = 3
						case "name":
							s.Name = "V"
						case "rendered":
							s.Name = "V ($)"
						}
						sb := []table.SortBy{s}
						if k == "multikey" {
							sb = []table.SortBy{{Name: "K", Mode: table.DscNumeric}, s}
						}
						var def string
						for d, dir := range []text.Direction{text.Default, text.LeftToRight, text.RightToLeft} {
							tw := build(set, o, dir, nil, sb)
							out := tw.Render()
							ord := ids(out)
							fmt.Fprintf(f, "%s/%d/%s/%s/%s/dir%d %v %q %q %q %q %q\n", sn, seed, o.name, mn, k, d, ord, out, tw.RenderHTML(), tw.RenderCSV(), tw.RenderTSV(), tw.RenderMarkdown())
							if d == 0 {
								def = out
								continue
							}
							total[mn]++
							if !reflect.DeepEqual(ord, ids(def)) {
								orderBad[mn]++
							}
							if !o.sep {
								if build(set, o, dir, ord, nil).Render() != out {
									presortBad++
								}
							}
							// every line and every non-empty cell keeps the modifier
							for _, line := range strings.Split(out, "\n") {
								if !strings.HasPrefix(line, dir.Modifier()) {
									markerBad++
								}
							}
							if strings.Count(out, dir.Modifier()+"id") != len(set) {
								markerBad++
							}
							if sn != "marker" && strip(out) != def {
								stripBad++
							}
						}
					}
				}
			}
		}
	}
	for _, mn := range modeNames {
		fmt.Printf("%-6s cases=%d order-differs-from-default=%d\n", mn, total[mn], orderBad[mn])
	}
	fmt.Printf("presorted-render-differs=%d marker-missing=%d stripped-differs-from-default=%d custom-saw-marker=%d\n", presortBad, markerBad, stripBad, customSeen)

	// neighbouring paths, no sorting involved
	for _, dir := range []text.Direction{text.Default, text.LeftToRight} {
		tw := table.NewWriter()
		tw.AppendRow(table.Row{""})
		tw.Style().Format.Direction = dir
		fmt.Printf("empty cell dir=%d csv=%q html=%q\n", dir, tw.RenderCSV(), tw.RenderHTML())
		tw = table.NewWriter()
		tw.AppendHeader(table.Row{"A", "B"})
		tw.AppendRows([]table.Row{{"x", 1}, {"y", 20}, {"z", 3}})
		tw.Style().Format.Direction = dir
		tw.FilterBy([]table.FilterBy{{Name: "B", Operator: table.GreaterThan, Value: 2}})
		fmt.Printf("filter dir=%d %q\n", dir, tw.RenderCSV())
	}
}
