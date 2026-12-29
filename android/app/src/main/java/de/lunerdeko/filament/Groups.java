package de.lunerdeko.filament;

import java.util.ArrayList;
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

    /** Reihenfolge: Material wie im Menü, dann Sorte (ohne Sorte zuletzt), Marke, Farbe. */
    public static List<Row> of(List<Stock.Spool> spools, String[] materials) {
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
            if (material == null || !material.title.equals(e.material)) {
                material = new Row(e.material, true);
                series = null;
                out.add(material);
            }
            String name = e.series.isEmpty() ? "Ohne Sorte" : e.series;
            if (series == null || !series.title.equals(name)) {
                // Gibt es beim Material gar keine Sorten, reicht seine Überschrift.
                boolean plain = e.series.isEmpty() && series == null;
                series = new Row(name, false);
                if (!plain) out.add(series);
            }
            for (Row head : new Row[]{material, series}) {
                head.rolls += e.count;
                head.grams += e.grams();
            }
            out.add(new Row(e));
        }
        return out;
    }
}
