package de.lunerdeko.filament;

import android.app.Activity;
import android.app.Dialog;
import android.text.InputFilter;
import android.text.InputType;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;

import org.json.JSONArray;
import org.json.JSONObject;

import java.util.ArrayList;
import java.util.List;
import java.util.function.Consumer;

/** Formular zum Anlegen und Bearbeiten, Felder wie auf dem PC. */
final class SpoolForm {
    private final Activity c;
    private final Stock stock;
    private final JSONObject colors;
    private final Stock.Spool start;
    private final Consumer<Stock.Spool> save;
    private final Runnable delete;
    private Stock.Spool e;
    private Dialog dialog;
    private LinearLayout body;
    private EditText hex, name, rest, count, barcode, note;

    SpoolForm(Activity c, Stock stock, JSONObject colors, Stock.Spool start, Consumer<Stock.Spool> save, Runnable delete) {
        this.c = c;
        this.stock = stock;
        this.colors = colors;
        this.start = start.copy();
        this.e = start.copy();
        this.save = save;
        this.delete = delete;
    }

    String done = ""; // beim Erfassen am Stück: was gerade gespeichert wurde

    void show() {
        body = Ui.column(c);
        dialog = Ui.dialog(c, body);
        dialog.setCanceledOnTouchOutside(false);
        texts();
        build();
        dialog.show();
    }

    private void texts() {
        hex = Ui.field(c, e.hex, "#FF6A13");
        name = Ui.field(c, e.color, "");
        rest = number(String.valueOf(e.rest));
        count = number(String.valueOf(e.count));
        barcode = Ui.field(c, e.barcodes.isEmpty() ? "" : e.barcodes.get(e.barcodes.size() - 1), "");
        note = Ui.field(c, e.note, "");
    }

    private EditText number(String value) {
        EditText f = Ui.field(c, value, "");
        f.setInputType(InputType.TYPE_CLASS_NUMBER);
        f.setFilters(new InputFilter[]{new InputFilter.LengthFilter(4)});
        return f;
    }

    /** Zahlenfeld zwischen − und +. */
    private LinearLayout stepper(EditText field) {
        if (field.getParent() != null) ((android.view.ViewGroup) field.getParent()).removeView(field);
        LinearLayout row = Ui.row(c);
        row.addView(Ui.button(c, "−", Ui.BUTTON, () -> step(field, -1)));
        row.addView(field, Ui.share(c, 8));
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(
                android.view.ViewGroup.LayoutParams.WRAP_CONTENT, android.view.ViewGroup.LayoutParams.WRAP_CONTENT);
        p.leftMargin = Ui.dp(c, 8);
        row.addView(Ui.button(c, "+", Ui.BUTTON, () -> step(field, 1)), p);
        return row;
    }

    private void step(EditText field, int by) {
        int n = 0;
        try {
            n = Integer.parseInt(field.getText().toString());
        } catch (NumberFormatException ignored) {
            // Leeres Feld zählt als 0.
        }
        field.setText(String.valueOf(Math.max(0, Math.min(Stock.MAX, n + by))));
        field.setSelection(field.getText().length());
    }

    private void line(String label, android.view.View view) {
        body.addView(Ui.text(c, label, 13, Ui.MUTED, true), Ui.wide(c, 8));
        if (view.getParent() != null) ((android.view.ViewGroup) view.getParent()).removeView(view);
        body.addView(view, Ui.wide(c, 2));
    }

    private void drop(String label, String value, Runnable open) {
        line(label, Ui.button(c, value + "  ▾", Ui.BUTTON, () -> {
            keep();
            open.run();
        }));
    }

    /** Getipptes übernehmen, bevor das Formular neu aufgebaut wird. */
    private void keep() {
        e.hex = hex.getText().toString().trim();
        e.color = name.getText().toString().trim();
    }

    private void build() {
        body.removeAllViews();
        body.addView(Ui.text(c, start.id == 0 ? "Filament hinzufügen" : "Filament bearbeiten", 18, Ui.ACCENT, true));
        if (!done.isEmpty()) body.addView(Ui.text(c, done, 14, Ui.TEXT, false), Ui.wide(c, 6));
        drop("Marke", e.brand, this::brandMenu);
        drop("Material", e.material, this::materialMenu);
        line("Sorte", Ui.text(c, e.series.isEmpty() ? "ohne (kommt mit der Farbe)" : e.series, 15, Ui.MUTED, false));
        drop("Durchmesser", MainActivity.size(e.diameter), this::diameterMenu);
        drop("Farbe", "Sorte und Farbe wählen", this::seriesMenu);
        line("Farbcode", hex);
        line("Farbname", name);
        drop("Gewicht", e.weight + " g", this::weightMenu);
        line("Rest (g)", rest);
        line("Anzahl", stepper(count));
        line("Barcode", barcode);
        line("Notiz", note);
        drop("Lagerort", e.location.isEmpty() ? "Kein Ort" : e.location, () -> MainActivity.placeMenu(c, stock, p -> {
            e.location = p;
            build();
        }));
        body.addView(Ui.button(c, "Speichern", Ui.ACCENT, this::submit), Ui.wide(c, 16));
        LinearLayout buttons = Ui.row(c);
        buttons.addView(Ui.button(c, "Zurücksetzen", Ui.BUTTON, () -> {
            e = start.copy();
            texts();
            build();
        }), Ui.share(c, 0));
        buttons.addView(Ui.button(c, "Abbrechen", Ui.BUTTON, dialog::dismiss), Ui.share(c, 8));
        body.addView(buttons, Ui.wide(c, 8));
        if (delete != null) {
            body.addView(Ui.button(c, "Löschen", Ui.DELETE, () -> Ui.ask(c, "Filament löschen?", null,
                    "Löschen", (Runnable) () -> {
                        dialog.dismiss();
                        delete.run();
                    })), Ui.wide(c, 8));
        }
    }

    private void brandMenu() {
        List<Ui.Item> items = new ArrayList<>();
        for (String b : stock.brands()) items.add(new Ui.Item(b, () -> {
            e.brand = b;
            build();
        }));
        items.add(new Ui.Item("Neu anlegen …", () -> prompt("Neue Marke", "", value -> {
            if (!value.isEmpty()) e.brand = value;
            build();
        })));
        Ui.menu(c, "Marke", items);
    }

    private void prompt(String title, String value, Consumer<String> done) {
        LinearLayout box = Ui.column(c);
        Dialog d = Ui.dialog(c, box);
        EditText field = Ui.field(c, value, "");
        box.addView(Ui.text(c, title, 17, Ui.TEXT, true));
        box.addView(field, Ui.wide(c, 8));
        box.addView(Ui.button(c, "OK", Ui.ACCENT, () -> {
            d.dismiss();
            done.accept(field.getText().toString().trim());
        }), Ui.wide(c, 10));
        d.show();
    }

    private void materialMenu() {
        List<Ui.Item> items = new ArrayList<>();
        for (String m : MainActivity.MATERIALS) items.add(new Ui.Item(m, () -> {
            if (!e.material.equals(m)) { // Farbe und Sorte gehören zum alten Material
                e.series = "";
                hex.setText("");
                name.setText("");
                e.hex = "";
                e.color = "";
            }
            e.material = m;
            if (!m.equals("TPU")) e.diameter = 1.75;
            build();
        }));
        Ui.menu(c, "Material", items);
    }

    private void diameterMenu() {
        List<Ui.Item> items = new ArrayList<>();
        double[] sizes = e.material.equals("TPU") ? new double[]{1.75, 2.85} : new double[]{1.75};
        for (double d : sizes) items.add(new Ui.Item(MainActivity.size(d), () -> {
            e.diameter = d;
            build();
        }));
        Ui.menu(c, "Durchmesser", items);
    }

    private void weightMenu() {
        List<Ui.Item> items = new ArrayList<>();
        for (int g : new int[]{250, 500, 750, 1000, 2000, 3000, 5000}) items.add(new Ui.Item(g + " g", () -> {
            String r = rest.getText().toString();
            if (r.isEmpty() || r.equals(String.valueOf(e.weight))) rest.setText(String.valueOf(g)); // voll bleibt voll
            e.weight = g;
            build();
        }));
        Ui.menu(c, "Gewicht", items);
    }

    private void setSeries(String series) {
        e.series = series;
        if (e.brand.equals("Bambu Lab") && e.material.equals("TPU")) e.diameter = series.equals("75A") ? 2.85 : 1.75;
    }

    private void ownColor(String series) {
        prompt("Farbcode, z. B. #FF6A13", hex.getText().toString(), value -> {
            String v = value.replace("#", "").toUpperCase();
            if (v.matches("[0-9A-F]{6}")) {
                hex.setText("#" + v);
                setSeries(series);
            }
            build();
        });
    }

    /** Immer alle Sorten, darunter die Farben der Sorte. */
    private void seriesMenu() {
        List<Ui.Item> items = new ArrayList<>();
        JSONObject brand = colors.optJSONObject(e.brand);
        JSONArray all = brand == null ? null : brand.optJSONArray(e.material);
        if (all == null) {
            for (String series : MainActivity.seriesOf(stock, e.material))
                items.add(new Ui.Item(e.material + " " + series, () -> ownColor(series)));
        } else {
            for (int i = 0; i < all.length(); i++) {
                JSONObject s = all.optJSONObject(i);
                String label = s.optString("Name");
                items.add(new Ui.Item(label, () -> colorMenu(label, s.optJSONArray("Colors"))));
            }
        }
        items.add(new Ui.Item("Eigene Farbe ohne Sorte …", () -> ownColor("")));
        Ui.menu(c, "Sorte", items);
    }

    private void colorMenu(String label, JSONArray list) {
        String series = MainActivity.seriesName(e.material, label);
        List<Ui.Item> items = new ArrayList<>();
        for (int i = 0; i < list.length(); i++) {
            JSONObject color = list.optJSONObject(i);
            String colorName = color.optString("Name"), code = color.optString("Hex");
            items.add(new Ui.Item(colorName, code, () -> {
                hex.setText(code);
                name.setText(colorName);
                setSeries(series);
                build();
            }));
        }
        items.add(new Ui.Item("Eigene Farbe …", () -> ownColor(series)));
        Ui.menu(c, label, items);
    }

    private void submit() {
        keep();
        String code = e.hex.replace("#", "").toUpperCase();
        int grams, rolls;
        try {
            rolls = Integer.parseInt(count.getText().toString());
            String r = rest.getText().toString();
            grams = r.isEmpty() ? e.weight : Integer.parseInt(r);
        } catch (NumberFormatException x) {
            Ui.ask(c, "Bitte bei Anzahl eine Zahl eingeben.", null);
            return;
        }
        if (!code.matches("[0-9A-F]{6}")) {
            Ui.ask(c, "Bitte eine Farbe wählen (Liste oder Code wie #FF6A13).", null);
            return;
        }
        if (grams > e.weight) {
            Ui.ask(c, "Rest: eine Zahl von 0 bis " + e.weight + " eingeben.", null);
            return;
        }
        if (grams == 0) rolls = 0; // leer gedruckt
        Stock.Spool out = e.copy();
        out.rest = grams;
        out.count = Math.min(rolls, Stock.MAX);
        out.hex = "#" + code;
        if (out.color.isEmpty()) out.color = out.hex;
        out.note = note.getText().toString().trim();
        // Das Feld zeigt den letzten Barcode; weitere bleiben erhalten.
        if (!out.barcodes.isEmpty()) out.barcodes.remove(out.barcodes.size() - 1);
        String b = barcode.getText().toString().trim();
        if (!b.isEmpty() && !out.barcodes.contains(b)) out.barcodes.add(b);
        dialog.dismiss();
        save.accept(out);
    }
}
