// Aufgeklappte Ordner der Seitenleiste teilen sich einen Rahmen.
package main

// folderGroups liefert je offenem Hauptordner die erste und letzte Zeile seiner Gruppe.
func folderGroups(rows []Row) (groups [][2]int) {
	for i := 0; i < len(rows); i++ {
		if rows[i].Depth != 0 || !rows[i].Open {
			continue
		}
		last := i
		for last+1 < len(rows) && rows[last+1].Depth > 0 {
			last++
		}
		if last > i {
			groups = append(groups, [2]int{i, last})
		}
		i = last
	}
	return
}
