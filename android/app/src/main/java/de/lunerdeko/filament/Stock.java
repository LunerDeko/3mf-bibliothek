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
        public int slot; // Platz im Drucker, 0: ohne
        public double diameter = 1.75;
        public long added; // zuletzt angelegt oder eingescannt, Sekunden seit 1970
        public List<String> barcodes = new ArrayList<>();

        public Spool copy() {
            Spool s = new Spool();
            s.id = id; s.weight = weight; s.rest = rest; s.count = count;
            s.brand = brand; s.material = material; s.series = series; s.color = color; s.hex = hex; s.note = note;
            s.uid = uid; s.location = location; s.slot = slot; s.added = added; s.diameter = diameter; s.barcodes = new ArrayList<>(barcodes);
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

    public static final String PRINTER = "printer", STORE = "store";

    /** Eine Einheit eines Druckers; square: Viererblock als 2×2. */
    public static class Unit {
        public int slots;
        public boolean square;

        public Unit(int slots, boolean square) {
            this.slots = slots;
            this.square = square;
        }
    }

    /** Einstellungen eines Ortes, gepflegt am PC. */
    public static class PlaceInfo {
        public String kind = "";
        public int slots, prio;
        public String id = ""; // Kennung im QR-Code, vergibt der PC
        public final List<Unit> units = new ArrayList<>();
    }

    public final java.util.Map<String, PlaceInfo> placeInfo = new java.util.LinkedHashMap<>();

    /** Wie info in printer.go: ohne eigene Einstellung sind Orte namens „AMS…“ Drucker. */
    public PlaceInfo info(String place) {
        PlaceInfo i = placeInfo.get(place);
        if (i != null && !i.kind.isEmpty()) return i;
        PlaceInfo out = new PlaceInfo();
        int slots = i == null ? 0 : i.slots, prio = i == null ? 0 : i.prio;
        if (!place.isEmpty() && (place.startsWith("AMS") || prio > 0 && prio < 5)) {
            out.kind = PRINTER;
            out.units.add(new Unit(slots > 0 ? slots : 4, false));
        } else {
            out.kind = STORE;
            out.slots = slots;
        }
        return out;
    }

    /** Der Ort zu einem Lagerort-Code (Kennung), null: unbekannt. */
    public String placeByCode(String code) {
        for (String p : places()) {
            PlaceInfo i = placeInfo.get(p);
            if (i != null && !i.id.isEmpty() && i.id.equals(code)) return p;
        }
        return null;
    }

    public boolean isPrinter(String place) { return info(place).kind.equals(PRINTER); }

    public List<String> printers() {
        List<String> out = places();
        out.removeIf(p -> !isPrinter(p));
        return out;
    }

    public List<String> stores() {
        List<String> out = places();
        out.removeIf(this::isPrinter);
        return out;
    }

    public int capacity(String place) {
        PlaceInfo i = info(place);
        if (!i.kind.equals(PRINTER)) return i.slots;
        int n = 0;
        for (Unit u : i.units) n += u.slots;
        return n;
    }

    public int held(String place) {
        int n = 0;
        for (Spool s : spools) if (s.location.equals(place)) n += s.count;
        return n;
    }

    /** „A1“: Buchstabe der Einheit und Platz darin. */
    public String slotName(String place, int slot) {
        int k = 0;
        for (Unit u : info(place).units) {
            if (slot <= u.slots) return "" + (char) ('A' + k % 26) + slot;
            slot -= u.slots;
            k++;
        }
        return "";
    }

    public String placeLabel(Spool e) {
        String n = e.slot > 0 ? slotName(e.location, e.slot) : "";
        return n.isEmpty() ? e.location : e.location + " · " + n;
    }

    /** Der Eintrag auf einem Platz, null: leer. */
    public Spool occupant(String place, int slot) {
        for (Spool s : spools) if (s.location.equals(place) && s.slot == slot && s.count > 0) return s;
        return null;
    }

    private int add1(Spool e) {
        e.id = 1;
        e.uid = "";
        for (Spool o : spools) e.id = Math.max(e.id, o.id + 1);
        spools.add(e);
        return e.id;
    }

    /** Trennt von einem Eintrag mit mehreren Rollen eine ab. */
    private int single(int id) {
        int i = index(id);
        if (i < 0 || spools.get(i).count <= 1) return id;
        spools.get(i).count--;
        Spool one = spools.get(i).copy();
        one.count = 1;
        one.slot = 0;
        one.barcodes.clear();
        return add1(one);
    }

    /** Legt eine volle Rolle mit gleichen am selben Ort zusammen. */
    private void settle(int id) {
        int i = index(id);
        if (i < 0 || spools.get(i).open() || spools.get(i).slot != 0) return;
        Spool e = spools.get(i);
        for (Spool o : spools) {
            if (o.id != e.id && !o.open() && o.slot == 0 && o.location.equals(e.location) && o.sameColor(e)
                    && o.color.equalsIgnoreCase(e.color) && o.diameter == e.diameter && o.weight == e.weight) {
                o.count = Math.min(MAX, o.count + e.count);
                o.added = Math.max(o.added, e.added);
                for (String c : e.barcodes) if (!o.barcodes.contains(c)) o.barcodes.add(c);
                spools.remove(i);
                return;
            }
        }
    }

    /** Legt eine Rolle auf einen Platz; was dort lag, wandert dorthin, wo die neue herkommt. */
    public int place(int id, String place, int slot) {
        int i = index(id);
        if (i < 0 || spools.get(i).count == 0 || spools.get(i).location.equals(place) && spools.get(i).slot == slot) return id;
        String from = spools.get(i).location;
        int fromSlot = spools.get(i).slot;
        Spool old = occupant(place, slot);
        id = single(id);
        Spool e = spools.get(index(id));
        e.location = place;
        e.slot = slot;
        if (old != null) {
            old.location = from;
            old.slot = fromSlot;
            settle(old.id);
        }
        return id;
    }

    /** Rollen ohne Platz bekommen die freien Plätze eines Druckers. */
    public void fillSlots(String place) {
        if (!isPrinter(place)) return;
        int slot = 1, n = capacity(place);
        while (true) {
            while (slot <= n && occupant(place, slot) != null) slot++;
            Spool next = null;
            for (Spool s : spools) {
                if (s.location.equals(place) && s.slot == 0 && s.count > 0) {
                    next = s;
                    break;
                }
            }
            if (slot > n || next == null) return;
            int id = single(next.id);
            spools.get(index(id)).slot = slot;
        }
    }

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
            part.slot = 0;
            part.barcodes.clear();
            put(part);
            return;
        }
        if (!e.open()) {
            for (Spool o : spools) { // dort schon dieselbe volle Rolle: zusammenzählen
                if (o.id != e.id && !o.open() && o.slot == 0 && o.location.equals(place) && o.sameColor(e) && o.color.equalsIgnoreCase(e.color)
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
        e.slot = 0;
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
                        && o.diameter == e.diameter && o.weight == e.weight && o.location.equals(e.location) && o.slot == e.slot) {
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
        if (n > 0 && e.count > 0 && (e.open() || e.slot > 0)) {
            Spool full = e.copy();
            full.id = 0; full.rest = e.weight; full.count = n; full.note = "";
            full.location = ""; // die neue liegt noch nirgends
            full.slot = 0;
            put(full);
        } else if (n > 0 && e.count == 0) {
            e.rest = e.weight;
            e.count = Math.min(MAX, n);
        } else {
            e.count = Math.max(0, Math.min(MAX, e.count + n));
        }
    }

    /** Bucht n neue volle Rollen wie diese an einem Ort ein; zurück kommt der Eintrag dort, 0: nichts. */
    public int addAt(int id, int n, String place, long now) {
        int i = index(id);
        if (i < 0 || n <= 0) return 0;
        Spool e = spools.get(i);
        if (e.count == 0) { // leerer Eintrag: er lebt am neuen Ort wieder auf
            e.count = Math.min(MAX, n);
            e.rest = e.weight;
            e.location = place;
            e.slot = 0;
            e.added = now;
            return id;
        }
        Spool full = e.copy();
        full.id = 0;
        full.rest = e.weight;
        full.count = Math.min(MAX, n);
        full.note = "";
        full.location = place;
        full.slot = 0;
        full.added = now;
        full.barcodes.clear(); // der Barcode bleibt beim vorhandenen Eintrag
        return put(full);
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
                    "" + s.weight, "" + s.rest, "" + s.count, s.note, s.location, "" + s.slot, codes.toString()));
        }
        for (String brand : stock.ownBrands) out.add("\u0002" + brand);
        java.util.Collections.sort(out);
        return out;
    }

    public void delete(int id) { spools.removeIf(s -> s.id == id); }
}
