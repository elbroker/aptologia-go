// Comando aptologia: lista el catálogo y muestra un CSV.
//
//	aptologia list
//	aptologia show <slug> [archivo.csv]
package main

import (
	"encoding/csv"
	"fmt"
	"os"

	aptologia "github.com/elbroker/aptologia-go"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "uso: aptologia list | show <slug> [archivo.csv]")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "list":
		ds, _ := aptologia.Datasets()
		for _, d := range ds {
			fmt.Printf("%-45s %3d archivos  %s\n", d.Slug, len(d.Files), d.URL)
		}
	case "show":
		if len(os.Args) < 3 {
			os.Exit(2)
		}
		d, err := aptologia.Get(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		file := d.Files[0].Name
		if len(os.Args) > 3 {
			file = os.Args[3]
		}
		h, rows, err := aptologia.ReadCSV(d.Slug, file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		w := csv.NewWriter(os.Stdout)
		w.Write(h)
		w.WriteAll(rows)
		fmt.Fprintf(os.Stderr, "\nFuente: Aptología (CC BY 4.0) — %s\n", d.URL)
	}
}
