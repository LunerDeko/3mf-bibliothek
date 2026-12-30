package de.lunerdeko.filament;

import java.util.ArrayList;
import java.util.List;

/** Bestandsregeln wie in filament.go der PC-App. Ohne Android, damit prüfbar. */
public class Stock {
    public static final int MAX = 9999;
    public static final String[] PRESET_BRANDS = {"Bambu Lab", "Marswork", "Sunlu"};

    public static class Spool {
        public int id, weight = 1000, rest = 1000, count = 1;
        public String brand = PRESET_BRANDS[0], material = "PLA", series = "", color = "", hex = "", note = "";
        public String uid = ""; // bleibende Kennung für den Abgleich mit dem PC
        public String location = ""; // Lagerort, z. B. "Kiste 2"
        public double diameter = 1.75;
        public long added; // zuletzt angelegt oder eingescannt, Sekunden seit 1970
        public List<String> barcodes = new ArrayList<>();

        public Spool copy() {
            Spool s = new Spool();
            s.id = id; s.weight = weight; s.rest = rest; s.count = count;
            s.brand = brand; s.material = material; s.series = series; s.color = color; s.hex = hex; s.note = note;
            s.uid = uid; s.location = location; s.added = added; s.diameter = diameter; s.barcodes = new ArrayList<>(barcodes);
            return s;
        }

        public String kind() { return (material + " " + series).trim(); }
        public boolean open() { return rest < weight; }
        public int grams() { return count == 0 ? 0 : (count - 1) * weight + rest; }

        void normalize() {
            if (weight <= 0) weight = 1000;
            if (rest <= 0 || rest > weight) rest = weight;
        }

        boolean sameColor(Spool o) {
            return brand.equalsIgnoreCase(o.brand) && material.equals(o.material)
                    && series.equals(o.series) && hex.equalsIgnoreCase(o.hex);
        }
    }

    public final List<Spool> spools = new ArrayList<>();
    public final List<String> ownBrands = new ArrayList<>();
    public final List<String> ownPlaces = new ArrayList<>(); // vom PC; leer: die Vorgabe

    public static final String[] DEFAULT_PLACES = {"Kiste 1", "Kiste 2", "Kiste 3", "Kiste 4", "Kiste 5",
            "AMS 2 Pro 1", "AMS 2 Pro 2", "AMS 2 Pro 3", "AMS3C"};

    public List<String> places() {
        return new ArrayList<>(ownPlaces.isEmpty() ? List.of(DEFAULT_PLACES) : ownPlaces);
    }

    /** Verlegt n Rollen eines Eintrags (wie move in places.go). */
    public void move(int id, int n, String place) {
        int i = index(id);
        if (i < 0 || n <= 0 || spools.get(i).location.equals(place)) return;
        Spool e = spools.get(i);
        if (!e.open() && n < e.count) { // nur ein Teil: die übrigen bleiben liegen
            e.count -= n;
            Spool part = e.copy();
            part.id = 0;
            part.count = n;
            part.location = place;
            part.barcodes.clear();
            put(part);
            return;
        }
        if (!e.open()) {
            for (Spool o : spools) { // dort schon dieselbe volle Rolle: zusammenzählen
                if (o.id != e.id && !o.open() && o.location.equals(place) && o.sameColor(e) && o.color.equalsIgnoreCase(e.color)
                        && o.diameter == e.diameter && o.weight == e.weight) {
                    o.count = Math.min(MAX, o.count + e.count);
                    o.added = Math.max(o.added, e.added);
                    for (String c : e.barcodes) if (!o.barcodes.contains(c)) o.barcodes.add(c);
                    spools.remove(i);
                    return;
                }
            }
        }
        e.location = place;
    }

    public List<String> brands() {
        List<String> list = new ArrayList<>(List.of(PRESET_BRANDS));
        for (String b : ownBrands) if (!containsFold(list, b)) list.add(b);
        return list;
    }

    static boolean containsFold(List<String> list, String s) {
        for (String e : list) if (e.equalsIgnoreCase(s)) return true;
        return false;
    }

    public int index(int id) {
        for (int i = 0; i < spools.size(); i++) if (spools.get(i).id == id) return i;
        return -1;
    }

    public int gramsOf(Spool e) {
        int g = 0;
        for (Spool o : spools) if (o.sameColor(e)) g += o.grams();
        return g;
    }

    public boolean hasFull(Spool e) {
        for (Spool o : spools) if (o.sameColor(e) && o.count > 0 && !o.open()) return true;
        return false;
    }

    public boolean low(Spool e) {
        int g = gramsOf(e);
        return e.count > 0 && g > 0 && g <= 1000;
    }

    /** Volle gleiche Rollen zählen zusammen, angebrochene stehen einzeln. */
    public int put(Spool value) {
        Spool e = value.copy();
        e.normalize();
        if (!e.brand.isEmpty() && !containsFold(brands(), e.brand)) ownBrands.add(e.brand);
        if (e.open() && e.count > 1) {
            int i = index(e.id);
            if (e.id != 0 && i >= 0 && !spools.get(i).open()) {
                Spool rest = e.copy();
                rest.id = 0; rest.rest = e.weight; rest.count = e.count - 1; rest.barcodes.clear();
                e.count = 1;
                int id = put(e);
                put(rest);
                return id;
            }
            Spool one = e.copy();
            one.count = 1;
            for (int n = 1; n < e.count; n++) {
                put(one);
                one.id = 0;
                one.barcodes.clear();
            }
            return put(one);
        }
        int at = index(e.id);
        if (e.id == 0 && !e.open()) {
            for (int i = 0; i < spools.size(); i++) {
                Spool o = spools.get(i);
                if (!o.open() && o.sameColor(e) && o.color.equalsIgnoreCase(e.color)
                        && o.diameter == e.diameter && o.weight == e.weight && o.location.equals(e.location)) {
                    at = i;
                    break;
                }
            }
            if (at >= 0) {
                Spool old = spools.get(at);
                e.id = old.id;
                e.count = Math.min(MAX, old.count + e.count);
                e.added = Math.max(e.added, old.added);
                if (e.note.isEmpty()) e.note = old.note;
                for (String c : old.barcodes) if (!e.barcodes.contains(c)) e.barcodes.add(c);
            }
        }
        for (int i = 0; i < spools.size(); i++) if (i != at) spools.get(i).barcodes.removeAll(e.barcodes);
        if (at >= 0) {
            e.uid = spools.get(at).uid;
            spools.set(at, e);
            return e.id;
        }
        e.id = 1;
        e.uid = ""; // neue Einträge bekommen beim Abgleich ihre eigene Kennung
        for (Spool o : spools) e.id = Math.max(e.id, o.id + 1);
        spools.add(e);
        return e.id;
    }

    /** Zu einer angebrochenen Spule kommt eine volle als eigener Eintrag. */
    public void add(int id, int n) {
        int i = index(id);
        if (i < 0) return;
        Spool e = spools.get(i);
        if (n > 0 && e.count > 0 && e.open()) {
            Spool full = e.copy();
            full.id = 0; full.rest = e.weight; full.count = n; full.note = "";
            full.location = ""; // die neue liegt noch nirgends
            put(full);
        } else if (n > 0 && e.count == 0) {
            e.rest = e.weight;
            e.count = Math.min(MAX, n);
        } else {
            e.count = Math.max(0, Math.min(MAX, e.count + n));
        }
    }

    public Spool byBarcode(String code) {
        for (Spool s : spools) if (s.barcodes.contains(code)) return s;
        return null;
    }

    /** Jeder Barcode gehört zu genau einem Eintrag. */
    public void assign(int id, String code) {
        int at = index(id);
        if (at < 0 || code.isEmpty()) return;
        for (Spool s : spools) s.barcodes.remove(code);
        spools.get(at).barcodes.add(code);
    }

    private int rollsOf(Spool e) {
        int n = 0;
        for (Spool o : spools) if (o.sameColor(e)) n += o.count;
        return n;
    }

    /**
     * Was zwischen zwei Ständen dazugekommen ist, count ist die Zahl der neuen Rollen (wie newSpools in sync.go).
     * Umbenanntes oder eine Rolle, die nur angebrochen wurde, zählt nicht.
     */
    public static List<Spool> gained(Stock before, Stock after) {
        List<Spool> out = new ArrayList<>();
        for (Spool now : after.spools) {
            Spool e = now.copy();
            for (Spool old : before.spools) if (!old.uid.isEmpty() && old.uid.equals(e.uid)) e.count -= old.count;
            if (e.count <= 0) continue;
            Spool same = null;
            for (Spool o : out) if (o.sameColor(e)) same = o;
            if (same == null) out.add(e);
            else same.count += e.count;
        }
        for (Spool e : out) e.count = Math.min(e.count, after.rollsOf(e) - before.rollsOf(e));
        out.removeIf(e -> e.count <= 0);
        return out;
    }

    /** true, wenn beide Stände inhaltlich gleich sind; Reihenfolge und Nummern zählen nicht. */
    public static boolean sameContent(Stock a, Stock b) {
        return fingerprint(a).equals(fingerprint(b));
    }

    private static List<String> fingerprint(Stock stock) {
        List<String> out = new ArrayList<>();
        for (Spool s : stock.spools) {
            List<String> codes = new ArrayList<>(s.barcodes);
            java.util.Collections.sort(codes);
            out.add(String.join("\u0001", s.uid, s.brand, s.material, s.series, s.color, s.hex, "" + s.diameter,
                    "" + s.weight, "" + s.rest, "" + s.count, s.note, s.location, codes.toString()));
        }
        for (String brand : stock.ownBrands) out.add("\u0002" + brand);
        java.util.Collections.sort(out);
        return out;
    }

    public void delete(int id) { spools.removeIf(s -> s.id == id); }
}
