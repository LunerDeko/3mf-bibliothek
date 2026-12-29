package de.lunerdeko.filament;

import java.util.ArrayList;
import java.util.Collection;
import java.util.Comparator;
import java.util.List;

/** Liste nach Material und Sorte gliedern. Ohne Android, damit prüfbar. */
public class Groups {
    /** Entweder eine Überschrift (spool == null) oder ein Filament. */
    public static class Row {
        public final Stock.Spool spool;
        public final String title;
        public final boolean main; // Material-Überschrift, sonst Sorte
        public int rolls, grams;
        public String key = ""; // zum Einklappen: "PLA" oder "PLA/Basic"
        public boolean closed;

        Row(String title, boolean main) {
            this.spool = null;
            this.title = title;
            this.main = main;
        }

        Row(Stock.Spool spool) {
            this.spool = spool;
            this.title = "";
            this.main = false;
        }
    }

    private static String seriesTitle(Stock.Spool e) { return e.series.isEmpty() ? "Ohne Sorte" : e.series; }

    /** Die Überschriften eines Eintrags: Material und Sorte. */
    public static String[] keys(Stock.Spool e) {
        return new String[]{e.material, e.material + "/" + seriesTitle(e)};
    }

    private static final List<String> SERIES = List.of("Basic", "Matte", "HF", "75A");

    /** Das zuletzt Hinzugefügte oben, ohne Überschriften. */
    public static List<Row> recent(List<Stock.Spool> spools) {
        List<Stock.Spool> sorted = new ArrayList<>(spools);
        // Ältere Einträge haben keinen Zeitpunkt, dort entscheidet die Nummer.
        sorted.sort(Comparator.comparingLong((Stock.Spool e) -> -e.added).thenComparingInt(e -> -e.id));
        List<Row> out = new ArrayList<>();
        for (Stock.Spool e : sorted) out.add(new Row(e));
        return out;
    }

    /**
     * Reihenfolge: Material wie im Menü, dann Sorte (ohne Sorte zuletzt), Marke, Farbe.
     * Was unter einer eingeklappten Überschrift steht, bekommt keine Zeile, zählt aber mit.
     */
    public static List<Row> of(List<Stock.Spool> spools, String[] materials, Collection<String> closed) {
        List<String> order = List.of(materials);
        List<Stock.Spool> sorted = new ArrayList<>(spools);
        sorted.sort(Comparator.comparingInt((Stock.Spool e) -> order.contains(e.material) ? order.indexOf(e.material) : order.size())
                .thenComparing(e -> e.material)
                .thenComparingInt(e -> e.series.isEmpty() ? SERIES.size() + 1
                        : SERIES.contains(e.series) ? SERIES.indexOf(e.series) : SERIES.size())
                .thenComparing(e -> e.series)
                .thenComparing(e -> (e.brand + " " + e.color).toLowerCase()));

        List<Row> out = new ArrayList<>();
        Row material = null, series = null;
        for (Stock.Spool e : sorted) {
            String[] keys = keys(e);
            if (material == null || !material.title.equals(e.material)) {
                material = new Row(e.material, true);
                material.key = keys[0];
                material.closed = closed.contains(keys[0]);
                series = null;
                out.add(material);
            }
            String name = seriesTitle(e);
            // Gibt es beim Material gar keine Sorten, reicht seine Überschrift.
            if (!material.closed && (series == null ? !e.series.isEmpty() : !series.title.equals(name))) {
                series = new Row(name, false);
                series.key = keys[1];
                series.closed = closed.contains(keys[1]);
                out.add(series);
            }
            material.rolls += e.count;
            material.grams += e.grams();
            if (material.closed) continue;
            if (series != null) {
                series.rolls += e.count;
                series.grams += e.grams();
            }
            if (series == null || !series.closed) out.add(new Row(e));
        }
        return out;
    }
}
