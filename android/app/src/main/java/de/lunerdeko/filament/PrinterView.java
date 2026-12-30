package de.lunerdeko.filament;

import android.app.Dialog;
import android.content.ClipData;
import android.text.Editable;
import android.text.TextWatcher;
import android.view.DragEvent;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.TextView;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

/** Die Drucker mit ihren Plätzen: antippen belegt, gedrückt halten und ziehen tauscht. */
final class PrinterView {
    private final MainActivity c;
    private final Stock stock;

    PrinterView(MainActivity c, Stock stock) {
        this.c = c;
        this.stock = stock;
    }

    private int dp(int v) { return Ui.dp(c, v); }

    private static String title(Stock.Spool e) { return e.color.isEmpty() ? e.hex : e.color; }

    /** Die Karte eines Druckers; width ist der Platz in der Liste in Pixeln. */
    View card(String printer, int width) {
        LinearLayout outer = Ui.column(c);
        outer.setPadding(0, dp(5), 0, dp(5));
        LinearLayout box = Ui.column(c);
        android.graphics.drawable.GradientDrawable frame = Ui.box(c, Ui.BACK, 12);
        frame.setStroke(dp(1), Ui.BUTTON);
        box.setBackground(frame);
        box.setPadding(dp(8), dp(10), dp(8), dp(10));
        outer.addView(box);

        int total = stock.capacity(printer);
        box.addView(Ui.text(c, printer + (total > 0 ? "   " + stock.held(printer) + "/" + total : ""), 16, Ui.ACCENT, true));
        List<Stock.Unit> units = stock.info(printer).units;
        if (units.isEmpty())
            box.addView(Ui.text(c, "Noch keine Einheit. Einheiten legst du am PC an.", 13, Ui.MUTED, false), Ui.wide(c, 8));
        int room = width - dp(16), first = 1;
        for (Stock.Unit u : units) {
            List<Integer> parts = Boards.parts(u.slots);
            for (int n : parts) {
                box.addView(block(printer, Boards.block(n, first, u.square, parts.size() == 1), room), Ui.wide(c, 8));
                first += n;
            }
        }
        for (Stock.Spool e : stock.spools) {
            if (!e.location.equals(printer) || e.slot != 0 || e.count == 0) continue;
            LinearLayout line = Ui.row(c);
            line.setBackground(Ui.box(c, Ui.CARD, 10));
            line.setPadding(dp(10), dp(10), dp(10), dp(10));
            line.addView(Ui.swatch(c, e.hex, 20));
            TextView label = Ui.text(c, "Ohne Platz: " + title(e) + (e.count > 1 ? " ×" + e.count : ""), 14, Ui.TEXT, false);
            label.setPadding(dp(10), 0, 0, 0);
            line.addView(label);
            line.setSoundEffectsEnabled(false);
            line.setOnClickListener(v -> looseMenu(e, printer));
            draggable(line, e.id);
            box.addView(line, Ui.wide(c, 8));
        }
        return outer;
    }

    private View block(String printer, Boards.Box b, int room) {
        // Jede Einheit der Zeichnung wird so groß wie ein dp, auf schmalen Geräten kleiner.
        float f = Math.min(c.getResources().getDisplayMetrics().density, room / (float) b.width);
        FrameLayout area = new FrameLayout(c);
        area.setBackground(Ui.box(c, Ui.CARD, 12));
        for (int[] s : b.slots) {
            FrameLayout.LayoutParams p = new FrameLayout.LayoutParams(Math.round(Boards.TILE_W * f), Math.round(Boards.TILE_H * f));
            p.leftMargin = Math.round(s[1] * f);
            p.topMargin = Math.round(s[2] * f);
            area.addView(slot(printer, s[0]), p);
        }
        LinearLayout centre = Ui.row(c);
        centre.setGravity(Gravity.CENTER_HORIZONTAL);
        centre.addView(area, new LinearLayout.LayoutParams(Math.round(b.width * f), Math.round(b.height * f)));
        return centre;
    }

    /** Platzname, Restbalken und darunter die Spule in ihrer Farbe. */
    private View slot(String printer, int number) {
        Stock.Spool e = stock.occupant(printer, number);
        LinearLayout tile = Ui.column(c);
        TextView name = Ui.text(c, stock.slotName(printer, number), 11, Ui.MUTED, true);
        name.setGravity(Gravity.CENTER);
        tile.addView(name, Ui.wide(c, 0));

        LinearLayout bar = Ui.row(c);
        bar.setBackground(Ui.box(c, Ui.BUTTON, 3));
        if (e != null) {
            View fill = new View(c);
            fill.setBackground(Ui.box(c, e.rest * 5 <= e.weight ? Ui.REST : Ui.ACCENT, 3));
            bar.addView(fill, new LinearLayout.LayoutParams(0, dp(4), e.rest));
            bar.addView(new View(c), new LinearLayout.LayoutParams(0, dp(4), e.weight - e.rest));
        }
        LinearLayout.LayoutParams under = Ui.wide(c, 1);
        under.height = dp(4);
        tile.addView(bar, under);

        LinearLayout body = Ui.column(c);
        body.setGravity(Gravity.CENTER);
        body.setPadding(dp(2), dp(2), dp(2), dp(2));
        int fill = e == null ? Ui.BUTTON : Ui.parse(e.hex);
        body.setBackground(frame(fill, e == null ? Ui.BUTTON : Ui.MUTED));
        if (e == null) {
            TextView empty = Ui.text(c, "leer", 12, Ui.MUTED, false);
            empty.setGravity(Gravity.CENTER);
            body.addView(empty, Ui.wide(c, 0));
        } else {
            int ink = Ui.on(fill);
            line(body, e.kind(), ink, true, 1);
            line(body, title(e), ink, false, 2);
            line(body, e.rest + " g", ink, false, 1);
        }
        LinearLayout.LayoutParams rest = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1);
        rest.topMargin = dp(3);
        tile.addView(body, rest);

        tile.setSoundEffectsEnabled(false);
        tile.setOnClickListener(v -> {
            if (e == null) pick(printer, number);
            else slotMenu(e, printer, number);
        });
        if (e != null) draggable(tile, e.id);
        tile.setOnDragListener((v, event) -> {
            if (!(event.getLocalState() instanceof Integer)) return false;
            switch (event.getAction()) {
                case DragEvent.ACTION_DRAG_ENTERED:
                    body.setBackground(frame(fill, Ui.ACCENT));
                    break;
                case DragEvent.ACTION_DRAG_EXITED:
                case DragEvent.ACTION_DRAG_ENDED:
                    body.setBackground(frame(fill, e == null ? Ui.BUTTON : Ui.MUTED));
                    break;
                case DragEvent.ACTION_DRAG_LOCATION:
                    c.scrollWhileDragging(v, event.getY());
                    break;
                case DragEvent.ACTION_DROP:
                    int id = (Integer) event.getLocalState();
                    // erst nach dem Loslassen neu aufbauen
                    v.post(() -> put(id, printer, number));
                    break;
                default:
                    break;
            }
            return true;
        });
        return tile;
    }

    private android.graphics.drawable.GradientDrawable frame(int fill, int edge) {
        android.graphics.drawable.GradientDrawable d = Ui.box(c, fill, 8);
        d.setStroke(dp(edge == Ui.ACCENT ? 3 : 1), edge);
        return d;
    }

    private void line(LinearLayout body, String text, int ink, boolean bold, int lines) {
        TextView t = Ui.text(c, text, 10, ink, bold);
        t.setGravity(Gravity.CENTER);
        t.setMaxLines(lines);
        t.setEllipsize(android.text.TextUtils.TruncateAt.END);
        body.addView(t);
    }

    private void draggable(View v, int id) {
        v.setOnLongClickListener(x -> x.startDragAndDrop(ClipData.newPlainText("", ""), new View.DragShadowBuilder(x), id, 0));
    }

    private void put(int id, String printer, int slot) {
        stock.place(id, printer, slot);
        c.saveOwn();
    }

    private void slotMenu(Stock.Spool e, String printer, int number) {
        Ui.menu(c, stock.slotName(printer, number) + " · " + title(e), List.of(
                new Ui.Item("Bearbeiten …", () -> c.edit(e, true, null)),
                new Ui.Item("Andere Rolle wählen …", () -> pick(printer, number)),
                new Ui.Item("Ins Lager legen …", () -> store(e))));
    }

    private void looseMenu(Stock.Spool e, String printer) {
        List<Ui.Item> items = new ArrayList<>();
        for (int n = 1; n <= stock.capacity(printer); n++) {
            int slot = n;
            if (stock.occupant(printer, n) == null)
                items.add(new Ui.Item("Auf Platz " + stock.slotName(printer, n), () -> put(e.id, printer, slot)));
        }
        items.add(new Ui.Item("Ins Lager legen …", () -> store(e)));
        items.add(new Ui.Item("Bearbeiten …", () -> c.edit(e, true, null)));
        Ui.menu(c, title(e), items);
    }

    private void store(Stock.Spool e) {
        List<String> places = stock.stores();
        places.add("");
        List<Ui.Item> items = new ArrayList<>();
        for (String p : places) items.add(new Ui.Item(MainActivity.placeText(p), () -> {
            stock.move(e.id, Math.max(1, e.count), p);
            c.saveOwn();
        }));
        Ui.menu(c, "Ins Lager", items);
    }

    /** Der eigene Bestand als Farbkacheln, nach Material und Sorte, mit Suche. */
    private void pick(String printer, int slot) {
        List<Stock.Spool> all = new ArrayList<>(stock.spools);
        all.removeIf(e -> e.count == 0);
        if (all.isEmpty()) {
            Ui.ask(c, "Keine Rolle vorrätig", null);
            return;
        }
        all.sort(Comparator.comparing((Stock.Spool e) -> (e.kind() + " " + title(e)).toLowerCase()));
        LinearLayout content = Ui.column(c);
        Dialog d = Ui.dialog(c, content);
        content.addView(Ui.text(c, "Platz " + stock.slotName(printer, slot) + " – " + printer, 16, Ui.ACCENT, true), Ui.wide(c, 0));
        EditText search = Ui.field(c, "", "Suchen: Farbe, Material, Marke …");
        content.addView(search, Ui.wide(c, 8));
        LinearLayout tiles = Ui.column(c);
        content.addView(tiles, Ui.wide(c, 0));
        Runnable fill = () -> {
            tiles.removeAllViews();
            String[] words = search.getText().toString().trim().toLowerCase().split("\\s+");
            String kind = null;
            LinearLayout row = null;
            for (Stock.Spool e : all) {
                String text = (e.kind() + " " + title(e) + " " + e.brand + " " + e.location).toLowerCase();
                boolean fits = true;
                for (String w : words) fits &= text.contains(w);
                if (!fits) continue;
                if (!e.kind().equals(kind)) {
                    kind = e.kind();
                    row = null;
                    tiles.addView(Ui.text(c, kind, 14, Ui.ACCENT, true), Ui.wide(c, 10));
                }
                if (row == null || row.getChildCount() == 3) {
                    row = Ui.row(c);
                    row.setWeightSum(3);
                    tiles.addView(row, Ui.wide(c, 6));
                }
                LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.MATCH_PARENT, 1);
                p.leftMargin = row.getChildCount() == 0 ? 0 : dp(6);
                row.addView(tile(e, () -> {
                    d.dismiss();
                    put(e.id, printer, slot);
                }), p);
            }
            if (kind == null) tiles.addView(Ui.text(c, "Keine Rolle passt zur Suche.", 14, Ui.MUTED, false), Ui.wide(c, 10));
        };
        search.addTextChangedListener(new TextWatcher() {
            public void beforeTextChanged(CharSequence s, int a, int b, int n) {}
            public void onTextChanged(CharSequence s, int a, int b, int n) {}
            public void afterTextChanged(Editable s) { fill.run(); }
        });
        fill.run();
        d.show();
    }

    private View tile(Stock.Spool e, Runnable action) {
        int fill = Ui.parse(e.hex), ink = Ui.on(fill);
        LinearLayout box = Ui.column(c);
        box.setGravity(Gravity.CENTER);
        box.setPadding(dp(4), dp(8), dp(4), dp(8));
        box.setMinimumHeight(dp(96));
        box.setBackground(frame(fill, Ui.MUTED));
        line(box, title(e), ink, true, 2);
        line(box, e.brand, ink, false, 1);
        line(box, e.rest + " g" + (e.count > 1 ? " ×" + e.count : ""), ink, false, 1);
        String where = stock.placeLabel(e);
        line(box, where.isEmpty() ? "Kein Ort" : where, ink, false, 1);
        box.setSoundEffectsEnabled(false);
        box.setOnClickListener(v -> action.run());
        return box;
    }
}
