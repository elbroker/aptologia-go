// Package aptologia es un cliente de datos abiertos de vivienda en Colombia.
//
// Incluye (embebidos) los CSV publicados por Aptología (https://www.aptologia.com/datos)
// —arriendo, venta, índices, temas de mercado y catastro— junto con el catálogo que
// enlaza cada dataset con su página exacta en aptologia.com.
//
// Datos: CC BY 4.0, «Fuente: Aptología» con enlace a la página del dataset.
// Código: MIT. Metodología: https://www.aptologia.com/datos/metodologia
package aptologia

import (
	"embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
)

//go:embed data
var dataFS embed.FS

// File describe un CSV de un dataset.
type File struct {
	Name   string `json:"name"`
	Rows   int    `json:"rows"`
	Source string `json:"source"` // URL exacta del CSV en aptologia.com
}

// Dataset describe un dataset abierto de Aptología.
type Dataset struct {
	Slug     string `json:"slug"`
	TitleES  string `json:"title_es"`
	TitleEN  string `json:"title_en"`
	URL      string `json:"url"` // página exacta en aptologia.com
	License  string `json:"license"`
	Temporal string `json:"temporal"`
	Spatial  string `json:"spatial"`
	Citation string `json:"citation"`
	Files    []File `json:"files"`
}

var (
	once    sync.Once
	catalog []Dataset
	catErr  error
)

func load() {
	b, err := dataFS.ReadFile("data/catalog.json")
	if err != nil {
		catErr = err
		return
	}
	catErr = json.Unmarshal(b, &catalog)
	sort.Slice(catalog, func(i, j int) bool { return catalog[i].Slug < catalog[j].Slug })
}

// Datasets devuelve el catálogo completo, ordenado por slug.
func Datasets() ([]Dataset, error) {
	once.Do(load)
	return catalog, catErr
}

// Get devuelve un dataset por su slug (por ejemplo "indice-arriendo").
func Get(slug string) (Dataset, error) {
	ds, err := Datasets()
	if err != nil {
		return Dataset{}, err
	}
	for _, d := range ds {
		if d.Slug == slug {
			return d, nil
		}
	}
	return Dataset{}, fmt.Errorf("aptologia: dataset %q no existe", slug)
}

// Search filtra datasets cuyo slug o títulos contienen q (sin distinguir mayúsculas).
func Search(q string) ([]Dataset, error) {
	ds, err := Datasets()
	if err != nil {
		return nil, err
	}
	q = strings.ToLower(q)
	var out []Dataset
	for _, d := range ds {
		if strings.Contains(strings.ToLower(d.Slug+" "+d.TitleES+" "+d.TitleEN), q) {
			out = append(out, d)
		}
	}
	return out, nil
}

// Open abre un CSV embebido de un dataset.
func Open(slug, file string) (fs.File, error) {
	return dataFS.Open("data/" + slug + "/" + file)
}

// ReadCSV lee un CSV embebido y devuelve la cabecera y las filas.
func ReadCSV(slug, file string) (header []string, rows [][]string, err error) {
	f, err := Open(slug, file)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	all, err := r.ReadAll()
	if err != nil || len(all) == 0 {
		return nil, nil, err
	}
	return all[0], all[1:], nil
}

// Records lee un CSV embebido como lista de mapas columna→valor.
func Records(slug, file string) ([]map[string]string, error) {
	h, rows, err := ReadCSV(slug, file)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]string, 0, len(rows))
	for _, r := range rows {
		m := make(map[string]string, len(h))
		for i, c := range h {
			if i < len(r) {
				m[c] = r[i]
			}
		}
		out = append(out, m)
	}
	return out, nil
}
