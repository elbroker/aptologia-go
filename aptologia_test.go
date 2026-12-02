package aptologia

import "testing"

func TestCatalogo(t *testing.T) {
	ds, err := Datasets()
	if err != nil || len(ds) == 0 {
		t.Fatalf("catálogo vacío: %v", err)
	}
	for _, d := range ds {
		if len(d.URL) < 20 || d.URL[:25] != "https://www.aptologia.com" {
			t.Errorf("%s: URL inesperada %q", d.Slug, d.URL)
		}
		for _, f := range d.Files {
			if _, _, err := ReadCSV(d.Slug, f.Name); err != nil {
				t.Errorf("%s/%s: %v", d.Slug, f.Name, err)
			}
		}
	}
}

func TestIndiceArriendo(t *testing.T) {
	d, err := Get("indice-arriendo")
	if err != nil {
		t.Fatal(err)
	}
	recs, err := Records(d.Slug, d.Files[0].Name)
	if err != nil || len(recs) == 0 {
		t.Fatalf("sin filas: %v", err)
	}
}
