package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

func main() {
	tw := table.NewWriter()
	tw.AppendRows([]table.Row{{"Arya", 3000}, {"Jon", 200}, {"Tyrion", 10000}})
	tw.SortBy([]table.SortBy{{Number: 2, Mode: table.AscNumeric}})
	tw.Style().Format.Direction = text.LeftToRight
	show := func(name string) { fmt.Printf("%s %q\n", name, tw.RenderCSV()) }
	fmt.Printf("%q\n", tw.Render())
	show("AscNumeric")
	tw.SortBy([]table.SortBy{{Number: 2, Mode: table.DscNumeric}})
	show("DscNumeric")
	tw.SortBy([]table.SortBy{{Number: 2, Mode: table.AscAlphaNumeric}})
	show("AscAlphaNumeric")
	tw.SortBy([]table.SortBy{{Number: 2, Mode: table.AscNumericAlpha}})
	show("AscNumericAlpha")
	var err error
	tw.SortBy([]table.SortBy{{Number: 2, CustomLess: func(a, b string) int {
		i, e := strconv.Atoi(a)
		if e != nil {
			err = e
		}
		j, _ := strconv.Atoi(b)
		return i - j
	}}})
	show("CustomLess Atoi")
	fmt.Println("Atoi error:", err)
	tw.SortBy([]table.SortBy{{Number: 2, CustomLess: func(a, b string) int {
		i, _ := strconv.Atoi(strings.TrimPrefix(a, "‪"))
		j, _ := strconv.Atoi(strings.TrimPrefix(b, "‪"))
		return i - j
	}}})
	show("CustomLess stripping")
	tw.AppendHeader(table.Row{"Name", "Salary"})
	tw.SetColumnConfigs([]table.ColumnConfig{{Name: "Salary", TransformerHeader: func(v interface{}) string { return fmt.Sprintf("%v ($)", v) }}})
	for _, n := range []string{"Salary", "Salary ($)", "‪Salary ($)"} {
		tw.SortBy([]table.SortBy{{Name: n, Mode: table.Dsc}})
		show(fmt.Sprintf("Dsc by %q", n))
	}
	tw.Style().Format.Direction = text.Default
	tw.SortBy([]table.SortBy{{Number: 2, Mode: table.AscNumeric}})
	show("AscNumeric no direction")
}
