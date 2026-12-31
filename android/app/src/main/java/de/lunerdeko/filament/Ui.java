package de.lunerdeko.filament;

import android.app.Dialog;
import android.content.Context;
import android.graphics.Typeface;
import android.graphics.drawable.ColorDrawable;
import android.graphics.drawable.GradientDrawable;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

import java.util.List;

/** Bausteine im Aussehen der PC-App: dunkle Flächen, runde Ecken, ohne Töne. */
final class Ui {
    // Die Farben setzt Theme; classic() ist der Ausgangsstand.
    static int BACK, SIDE, CARD, BUTTON, ACCENT, TEXT, MUTED, DELETE, WARN, YELLOW, LOW, REST;
    static int BAR_ORANGE, BAR_YELLOW, BAR_GREEN, BED;
    /** Ab wie vielen Gramm der Restbalken orange, gelb und grün ist; kommt beim Abgleich vom PC. */
    static int[] STEPS = {150, 400, 750};

    static int barColor(int rest) {
        return rest >= STEPS[2] ? BAR_GREEN : rest >= STEPS[1] ? BAR_YELLOW : rest >= STEPS[0] ? BAR_ORANGE : REST;
    }

    static {
        classic();
    }

    static void classic() {
        BACK = 0xFF242428;
        SIDE = 0xFF2D2D31;
        CARD = 0xFF303035;
        BUTTON = 0xFF414146;
        ACCENT = 0xFF00AE42;
        TEXT = 0xFFEFEFF0;
        MUTED = 0xFF9C9CA2;
        DELETE = 0xFFA93A3A;
        WARN = LOW = REST = 0xFFE07B35;
        YELLOW = 0xFFF2C94C;
    }

    static boolean dark(int c) { return ((c >> 16) & 255) * 3 + ((c >> 8) & 255) * 6 + (c & 255) < 1400; }

    /** Schrift auf einer farbigen Fläche. */
    static int on(int fill) {
        if (!dark(fill)) return 0xFF111111;
        return dark(TEXT) ? 0xFFFFFFFF : TEXT;
    }

    static int dp(Context c, int v) { return Math.round(v * c.getResources().getDisplayMetrics().density); }

    static GradientDrawable box(Context c, int color, int radius) {
        GradientDrawable d = new GradientDrawable();
        d.setColor(color);
        d.setCornerRadius(dp(c, radius));
        return d;
    }

    static TextView text(Context c, String s, int sp, int color, boolean bold) {
        TextView t = new TextView(c);
        t.setText(s);
        t.setTextSize(sp);
        t.setTextColor(color);
        if (bold) t.setTypeface(Typeface.DEFAULT, Typeface.BOLD);
        return t;
    }

    static TextView button(Context c, String label, int color, Runnable action) {
        TextView b = text(c, label, 15, on(color), true);
        b.setGravity(Gravity.CENTER);
        b.setBackground(box(c, color, 10));
        b.setPadding(dp(c, 12), dp(c, 10), dp(c, 12), dp(c, 10));
        b.setMinHeight(dp(c, 44));
        b.setMinWidth(dp(c, 44));
        b.setSoundEffectsEnabled(false);
        b.setOnClickListener(v -> action.run());
        return b;
    }

    static EditText field(Context c, String value, String hint) {
        EditText e = new EditText(c);
        e.setText(value);
        e.setHint(hint);
        e.setSingleLine(true);
        e.setTextSize(15);
        e.setTextColor(TEXT);
        e.setHintTextColor(MUTED);
        e.setBackground(box(c, CARD, 10));
        e.setPadding(dp(c, 12), dp(c, 10), dp(c, 12), dp(c, 10));
        return e;
    }

    static View swatch(Context c, String hex, int size) {
        View v = new View(c);
        GradientDrawable d = box(c, parse(hex), 6);
        d.setStroke(Math.max(1, dp(c, 1)), 0xFF85858B);
        v.setBackground(d);
        v.setLayoutParams(new LinearLayout.LayoutParams(dp(c, size), dp(c, size)));
        return v;
    }

    static int parse(String hex) {
        try {
            return 0xFF000000 | Integer.parseInt(hex.replace("#", ""), 16);
        } catch (NumberFormatException e) {
            return BUTTON;
        }
    }

    static LinearLayout column(Context c) {
        LinearLayout l = new LinearLayout(c);
        l.setOrientation(LinearLayout.VERTICAL);
        return l;
    }

    static LinearLayout row(Context c) {
        LinearLayout l = new LinearLayout(c);
        l.setGravity(Gravity.CENTER_VERTICAL);
        return l;
    }

    static LinearLayout.LayoutParams wide(Context c, int top) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        p.topMargin = dp(c, top);
        return p;
    }

    static LinearLayout.LayoutParams share(Context c, int left) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1);
        p.leftMargin = dp(c, left);
        return p;
    }

    static class Item {
        final String label, swatch;
        final Runnable action;

        Item(String label, Runnable action) { this(label, null, action); }

        Item(String label, String swatch, Runnable action) {
            this.label = label;
            this.swatch = swatch;
            this.action = action;
        }
    }

    static Dialog dialog(Context c, View content) {
        Dialog d = new Dialog(c);
        d.requestWindowFeature(1); // ohne Titelleiste
        LinearLayout frame = column(c);
        frame.setBackground(box(c, SIDE, 16));
        frame.setPadding(dp(c, 14), dp(c, 14), dp(c, 14), dp(c, 14));
        ScrollView scroll = new ScrollView(c);
        scroll.addView(content);
        frame.addView(scroll);
        d.setContentView(frame);
        if (d.getWindow() != null) d.getWindow().setBackgroundDrawable(new ColorDrawable(0));
        OPEN.put(d, true);
        fit(d);
        return d;
    }

    private static final java.util.Map<Dialog, Boolean> OPEN = new java.util.WeakHashMap<>();

    /** Breite passend zum Bildschirm, im Querformat nicht breiter als 520 dp. */
    private static void fit(Dialog d) {
        if (d.getWindow() == null) return;
        Context c = d.getContext();
        int screen = c.getResources().getDisplayMetrics().widthPixels;
        d.getWindow().setLayout(Math.min((int) (screen * 0.92), dp(c, 520)), ViewGroup.LayoutParams.WRAP_CONTENT);
    }

    static boolean anyOpen() {
        for (Dialog d : OPEN.keySet()) if (d.isShowing()) return true;
        return false;
    }

    /** Wartefenster, das nichts anklicken lässt; danach dismiss(). */
    static Dialog busy(Context c, String message) {
        LinearLayout list = column(c);
        list.addView(text(c, message, 15, TEXT, true), wide(c, 0));
        Dialog d = dialog(c, list);
        d.setCancelable(false);
        d.show();
        return d;
    }

    /** Nach dem Drehen alle offenen Fenster neu anpassen. */
    static void refit() {
        for (Dialog d : OPEN.keySet()) if (d.isShowing()) fit(d);
    }

    /** Auswahlfenster, das offen bleibt und neu gefüllt werden kann (für Untermenüs). */
    static class Sheet {
        private final Context c;
        private final LinearLayout list;
        private final Dialog dialog;

        private Sheet(Context c) {
            this.c = c;
            list = column(c);
            dialog = dialog(c, list);
        }

        void clear(String title) {
            list.removeAllViews();
            list.addView(text(c, title, 16, ACCENT, true), wide(c, 0));
        }

        void heading(String label) {
            list.addView(text(c, label, 13, MUTED, true), wide(c, 12));
        }

        /** Die aktuelle Auswahl ist grün geschrieben. */
        void add(String label, boolean chosen, Runnable action) {
            LinearLayout line = row(c);
            line.setBackground(box(c, CARD, 10));
            line.setPadding(dp(c, 12), dp(c, 12), dp(c, 12), dp(c, 12));
            line.setSoundEffectsEnabled(false);
            line.addView(text(c, label, 15, chosen ? ACCENT : TEXT, chosen));
            line.setOnClickListener(v -> action.run());
            list.addView(line, wide(c, 6));
        }

        void show() { dialog.show(); }

        void close() { dialog.dismiss(); }
    }

    static Sheet sheet(Context c) { return new Sheet(c); }

    /** Auswahlliste. */
    static void menu(Context c, String title, List<Item> items) {
        LinearLayout list = column(c);
        Dialog d = dialog(c, list);
        if (title != null) list.addView(text(c, title, 16, ACCENT, true), wide(c, 0));
        for (Item item : items) {
            LinearLayout line = row(c);
            line.setBackground(box(c, CARD, 10));
            line.setPadding(dp(c, 12), dp(c, 12), dp(c, 12), dp(c, 12));
            line.setSoundEffectsEnabled(false);
            if (item.swatch != null) line.addView(swatch(c, item.swatch, 20));
            TextView label = text(c, item.label, 15, TEXT, false);
            if (item.swatch != null) label.setPadding(dp(c, 10), 0, 0, 0);
            line.addView(label);
            line.setOnClickListener(v -> {
                d.dismiss();
                item.action.run();
            });
            list.addView(line, wide(c, 6));
        }
        d.show();
    }

    /** Frage mit Knöpfen untereinander; der letzte ist immer "Abbrechen". */
    static void ask(Context c, String title, String message, Object... choices) {
        LinearLayout list = column(c);
        Dialog d = dialog(c, list);
        list.addView(text(c, title, 17, TEXT, true), wide(c, 0));
        if (message != null) list.addView(text(c, message, 14, MUTED, false), wide(c, 8));
        for (int i = 0; i + 1 < choices.length; i += 2) {
            String label = (String) choices[i];
            Runnable action = (Runnable) choices[i + 1];
            list.addView(button(c, label, label.equals("Löschen") || label.equals("Ersetzen") ? DELETE : ACCENT, () -> {
                d.dismiss();
                action.run();
            }), wide(c, 10));
        }
        list.addView(button(c, choices.length == 0 ? "OK" : "Abbrechen", BUTTON, d::dismiss), wide(c, 10));
        d.show();
    }
}
