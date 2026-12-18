package bigquery

// Synthetic districts on a longitude/latitude grid. Each row demonstrates a
// different geography family and also carries two measures for charting.
func atlas() Result {
	r := Result{Columns: []string{"district", "orders", "revenue", "boundary", "hub"}, Types: []string{"STRING", "INT64", "NUMERIC", "GEOGRAPHY", "GEOGRAPHY"}}
	for _, values := range [][]string{
		{"Northbank", "84", "6480", "POLYGON((-3 54,-1.7 54,-1.3 54.45,-1.5 55.35,-2.5 55.5,-3 55,-3 54),(-2.5 54.35,-2.5 54.95,-1.95 54.95,-1.95 54.35,-2.5 54.35))", "POINT(-2.7 55.2)"},
		{"Islands", "52", "3220", "MULTIPOLYGON(((0 54.6,0.65 54.4,1.35 54.8,0.45 55.5,0 54.6)),((1.5 54.15,2.4 54.15,2.7 54.65,2.1 54.95,1.5 54.15)))", "POINT(0.65 54.95)"},
		{"Canal", "113", "8150", "LINESTRING(-3.2 53.55,-2.1 53.2,-1.35 53.55,-0.25 53.25,0.45 53.75,1.35 53.3,2.9 53.55)", "POINT(-1.35 53.55)"},
		{"Harbour", "72", "5860", "POINT(-0.65 54.65)", "POINT(-0.65 54.65)"},
		{"Westport", "38", "2970", "MULTIPOINT((-3 52.75),(-2.6 52.25),(-2.2 52.52),(-1.95 52.12))", "POINT(-2.6 52.25)"},
		{"Junction", "132", "7630", "MULTILINESTRING((-1.4 52.8,-0.95 52.45,-0.15 52.6,0.1 52.25,0 51.85),(-1.35 51.9,-0.95 52.45,-0.4 52.87))", "POINT(-0.95 52.45)"},
		{"Eastside", "96", "9490", "GEOMETRYCOLLECTION(POINT(1 52.7),LINESTRING(1.05 52.6,1.25 52.35,1.7 52.3),POLYGON((1.7 52,2.65 51.9,2.85 52.5,2.3 52.85,1.7 52.5,1.7 52)))", "POINT(2.3 52.3)"},
	} {
		r.Rows = append(r.Rows, Row{Values: values})
	}
	r.Total = uint64(len(r.Rows))
	return r
}

// Approximate city centers for the offline zoom walkthrough.
func worldCities() Result {
	r := Result{Columns: []string{"city", "location"}, Types: []string{"STRING", "GEOGRAPHY"}}
	for _, pair := range [][2]string{
		{"London", "POINT(-0.1276 51.5072)"}, {"New York", "POINT(-74.006 40.713)"},
		{"São Paulo", "POINT(-46.633 -23.551)"}, {"Nairobi", "POINT(36.822 -1.292)"},
		{"Mumbai", "POINT(72.878 19.076)"}, {"Tokyo", "POINT(139.692 35.690)"},
		{"Sydney", "POINT(151.209 -33.869)"},
	} {
		r.Rows = append(r.Rows, Row{Values: []string{pair[0], pair[1]}})
	}
	r.Total = uint64(len(r.Rows))
	return r
}
