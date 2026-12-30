package de.lunerdeko.filament;

import android.content.Context;
import android.content.SharedPreferences;

import org.json.JSONException;
import org.json.JSONObject;

/** Farbschema: Klassisch, Modern oder das beim Abgleich erhaltene vom PC. */
final class Theme {
    static final String CLASSIC = "klassisch", MODERN = "modern", PC = "pc";

    // Schlüssel wie in der PC-App (theme.go).
    private static final String MODERN_COLORS = "{\"hintergrund\":\"#111A1C\",\"seitenleiste\":\"#172225\",\"kachel\":\"#1B272A\","
            + "\"knopf\":\"#EAC26A\",\"schrift\":\"#E9EEEE\",\"loeschen\":\"#B0453F\"}";

    private static SharedPreferences prefs(Context c) { return c.getSharedPreferences("farben", 0); }

    static boolean hasPc(Context c) { return !prefs(c).getString("pc", "").isEmpty(); }

    /** Ohne eigene Wahl gilt das Schema vom PC, sobald eines da ist. */
    static String chosen(Context c) { return prefs(c).getString("schema", hasPc(c) ? PC : CLASSIC); }

    static void choose(Context c, String scheme) {
        prefs(c).edit().putString("schema", scheme).apply();
        apply(c);
    }

    /** Merkt die Farben vom PC; true, wenn sich dadurch die Anzeige ändert. */
    static boolean fromPc(Context c, String json) {
        if (json.equals(prefs(c).getString("pc", ""))) return false;
        prefs(c).edit().putString("pc", json).apply();
        apply(c);
        return chosen(c).equals(PC);
    }

    static void apply(Context c) {
        String scheme = chosen(c);
        String json = scheme.equals(MODERN) ? MODERN_COLORS : scheme.equals(PC) ? prefs(c).getString("pc", "") : "";
        JSONObject o = null;
        try {
            if (!json.isEmpty()) o = new JSONObject(json);
        } catch (JSONException e) {
            // Unlesbar: dann gilt Klassisch.
        }
        Ui.classic();
        if (o == null) return;
        Ui.BACK = get(o, "hintergrund", Ui.BACK);
        Ui.SIDE = get(o, "seitenleiste", Ui.SIDE);
        Ui.CARD = get(o, "kachel", Ui.CARD);
        Ui.TEXT = get(o, "schrift", Ui.TEXT);
        Ui.ACCENT = get(o, "knopf", Ui.ACCENT);
        Ui.DELETE = get(o, "loeschen", Ui.DELETE);
        Ui.BUTTON = mix(Ui.CARD, Ui.TEXT, 9);
        Ui.MUTED = mix(Ui.TEXT, Ui.BACK, 35);
        int red = mix(Ui.DELETE, Ui.TEXT, 35), yellow = Ui.dark(Ui.CARD) ? 0xFFF2C94C : 0xFF8A6A00;
        Ui.LOW = get(o, "knapp", red);
        Ui.WARN = get(o, "fehlt", red);
        Ui.YELLOW = get(o, "angebrochen", yellow);
        Ui.REST = get(o, "restbalken", 0xFFF07B24);
    }

    private static int get(JSONObject o, String key, int fallback) {
        String v = o.optString(key, "");
        return v.matches("#[0-9A-Fa-f]{6}") ? Ui.parse(v) : fallback;
    }

    /** p Prozent von b in a. */
    private static int mix(int a, int b, int p) {
        int out = 0xFF000000;
        for (int s = 0; s <= 16; s += 8)
            out |= ((((a >> s) & 255) * (100 - p) + ((b >> s) & 255) * p) / 100) << s;
        return out;
    }
}
