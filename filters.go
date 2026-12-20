package main

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type Filters struct {
	MinCreation int    // "From" box for creation date
	MaxCreation int    // "To" box for creation date
	MinAlbum    int    // "From" box for first album year
	MaxAlbum    int    // "To" box for first album year
	Members     []int  // ticked member boxes, e.g. [1 6]
	Locations   string // ticked locations, e.g. ["texas-usa"]

	// "texas-usa" that we selected
	// "texas-usa" - london

	// one place ["inside" , "london" , "texax" ]
	// many two ["1" "2" "3"]
}

func parseFilters(q url.Values) (Filters, error) {
	var filters Filters
	minCreation := q.Get("minCreation")
	if minCreation != "" {
		number, err := strconv.Atoi(minCreation)
		if err != nil {
			return filters, err
		}
		filters.MinCreation = number

	}

	maxCreation := q.Get("maxCreation")
	if maxCreation != "" {
		number, err := strconv.Atoi(maxCreation)
		if err != nil {
			return filters, err
		}
		filters.MaxCreation = number
	}

	minAlbum := q.Get("minAlbum")
	if minAlbum != "" {
		number, err := strconv.Atoi(minAlbum)
		if err != nil {
			return filters, err
		}
		filters.MinAlbum = number
	}

	maxAlbum := q.Get("maxAlbum")
	if maxAlbum != "" {
		number, err := strconv.Atoi(maxAlbum)
		if err != nil {
			return filters, err
		}
		filters.MaxAlbum = number
	}

	for _, text := range q["members"] {
		number, err := strconv.Atoi(text)
		if err != nil {
			return filters, err
		}
		filters.Members = append(filters.Members, number)
	}

	filters.Locations = q.Get("locations")

	return filters, nil // nil means there are no error fam

}

func matches(artist Artist, locations []string, filters Filters) bool {
	// 2000	 					// 1997 				2000
	if filters.MinCreation != 0 && artist.CreationDate < filters.MinCreation {
		return false
	}
	if filters.MaxCreation != 0 && artist.CreationDate > filters.MaxCreation {
		return false
	}
	// gate 2: first album
	parts := strings.Split(artist.FirstAlbum, "-") // "14-02-1990" → ["14" "02" "1990"]
	if len(parts) != 3 {
		return false
	}
	albumYear, err := strconv.Atoi(parts[2]) // "1990" → 1990
	if err != nil {
		return false
	}
	if filters.MinAlbum != 0 && albumYear < filters.MinAlbum {
		return false
	}
	if filters.MaxAlbum != 0 && albumYear > filters.MaxAlbum {
		return false
	}
	if len(filters.Members) > 0 && !slices.Contains(filters.Members, len(artist.Members)) {
		return false
	} // kinda of this band is wrong get it out
	// gate 4: locations
	// texas- usa 							// texax-usa , texasusa
	// true 							// false
	if filters.Locations != "" && !playedIn(locations, filters.Locations) {
		return false // will be exculded
	}
	return true
}

// playedIn reports whether any concert location is inside any picked region.
// locations: this band's concerts, e.g. ["seattle-washington-usa", "london-uk"]
// picked:    regions the user ticked, e.g. ["washington-usa"]
func playedIn(locations []string, picked string) bool {
	// each ticked region
	for _, loc := range locations { // each concert of this band
		if loc == picked || strings.HasSuffix(loc, "-"+picked) {
			return true // found one match → that's enough
		}

	}
	return false // checked everything, no match
}

// HomePage is what index.html receives.
type HomePage struct {
	Artists       []Artist
	CreationYears []int
	AlbumYears    []int
	Locations     []string
}

// uniqueLocations collects every concert location once, in alphabetical order.
func uniqueLocations(index []Location) []string {
	var list []string
	for _, item := range index { // each artist
		for _, loc := range item.Locations { // each concert location of that artist
			if !slices.Contains(list, loc) {
				list = append(list, loc)
			}
		}
	}
	slices.Sort(list)
	return list
}

// years makes a list like [1958 1959 ... 2015].
func years(from, to int) []int {
	var list []int
	for year := from; year <= to; year++ {
		list = append(list, year)
	}
	return list
}
