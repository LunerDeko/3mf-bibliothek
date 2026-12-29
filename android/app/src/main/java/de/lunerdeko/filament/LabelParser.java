package de.lunerdeko.filament;

import java.util.List;
import java.util.Locale;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/** Liest aus dem Text eines Karton-Etiketts Sorte, Farbe, Gewicht und Durchmesser. Ohne Android, damit prüfbar. */
final class LabelParser {
    /** Eine Farbe der Bambu-Liste: label ist die Sorte wie auf dem Etikett ("PLA Basic"). */
    static final class Entry {
        final String material, label, color, hex;

        Entry(String material, String label, String color, String hex) {
            this.material = material;
            this.label = label.replace(" ≈", "");
            this.color = color;
            this.hex = hex;
        }
    }

    static final class Result {
        String material = "", label = "", color = "", hex = "";
        int weight; // 0: nicht gelesen
        double diameter;
    }

    private static String words(String s) {
        return " " + s.toUpperCase(Locale.ROOT).replaceAll("[^\\p{L}\\p{N}+]+", " ").trim() + " ";
    }

    private static boolean has(String text, String part) {
        String p = words(part);
        if (text.contains(p)) return true;
        // Die Texterkennung verschluckt manchmal Leerzeichen.
        String tight = p.replace(" ", "");
        return tight.length() >= 6 && text.contains(" " + tight + " ");
    }

    static Result parse(String raw, List<Entry> catalog) {
        Result out = new Result();
        String text = words(raw);
        for (Entry e : catalog)
            if (e.label.length() > out.label.length() && has(text, e.label)) {
                out.label = e.label;
                out.material = e.material;
            }
        // Farbe: am liebsten eine Zeile, die genau so heißt, sonst der längste Name im Text.
        int best = 0;
        for (Entry e : catalog) {
            if (!e.label.equals(out.label) || !has(text, e.color)) continue;
            int score = e.color.length();
            for (String line : raw.split("\n"))
                if (words(line).equals(words(e.color))) score += 1000;
            if (score > best) {
                best = score;
                out.color = e.color;
                out.hex = e.hex;
            }
        }
        Matcher kg = Pattern.compile("(\\d+(?:[.,]\\d+)?)\\s*[kK][gG]\\b").matcher(raw);
        Matcher g = Pattern.compile("\\b(250|500|750)\\s*g\\b").matcher(raw);
        if (kg.find()) out.weight = (int) Math.round(Double.parseDouble(kg.group(1).replace(',', '.')) * 1000);
        else if (g.find()) out.weight = Integer.parseInt(g.group(1));
        if (out.weight > 9999) out.weight = 0;
        Matcher d = Pattern.compile("(?<![\\d.,])(1[.,]75|2[.,]85)(?![\\d])").matcher(raw);
        if (d.find()) out.diameter = Double.parseDouble(d.group(1).replace(',', '.'));
        return out;
    }
}
