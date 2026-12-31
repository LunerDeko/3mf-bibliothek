package de.lunerdeko.filament;

import android.app.Dialog;
import android.content.SharedPreferences;
import android.widget.EditText;
import android.widget.LinearLayout;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.File;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.text.SimpleDateFormat;
import java.util.ArrayList;
import java.util.Date;
import java.util.List;
import java.util.Locale;

/** Abgleich mit der PC-App: koppeln, suchen, Bestände zusammenführen lassen. */
final class Sync {
    private final MainActivity c;
    private final SharedPreferences prefs;
    private boolean running;
    private long lastTry;
    private String last = "";

    Sync(MainActivity c) {
        this.c = c;
        prefs = c.getSharedPreferences("abgleich", 0);
    }

    /** Stand, auf den sich beide beim letzten Mal geeinigt haben. */
    private File base() { return new File(c.getFilesDir(), "sync_base.json"); }

    private String code() { return prefs.getString("code", ""); }

    String status() { return last; }

    void start() {
        if (running) return;
        if (c.broken()) {
            Ui.ask(c, "Nicht abgeglichen", "Die vorhandene Datei ist nicht lesbar. Bitte erst einen Bestand importieren.");
        } else if (code().isEmpty()) {
            pair();
        } else {
            connect(true);
        }
    }

    /** Beim Öffnen der App still abgleichen, wenn der PC erreichbar ist. */
    void auto() {
        long now = System.currentTimeMillis();
        if (running || c.broken() || code().isEmpty() || !base().exists() || now - lastTry < 60_000) return;
        connect(false);
    }

    private void pair() {
        LinearLayout list = Ui.column(c);
        Dialog d = Ui.dialog(c, list);
        list.addView(Ui.text(c, "Mit dem PC koppeln", 17, Ui.TEXT, true), Ui.wide(c, 0));
        list.addView(Ui.text(c, "Am PC in der Filament-Bibliothek auf „Handy-Abgleich“ klicken und den Code hier eingeben.", 14, Ui.MUTED, false), Ui.wide(c, 8));
        EditText code = Ui.field(c, "", "Kopplungscode");
        code.setInputType(android.text.InputType.TYPE_CLASS_TEXT | android.text.InputType.TYPE_TEXT_FLAG_CAP_CHARACTERS
                | android.text.InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS);
        list.addView(code, Ui.wide(c, 10));
        EditText address = Ui.field(c, prefs.getString("host", ""), "Adresse des PCs (leer: wird gesucht)");
        list.addView(address, Ui.wide(c, 8));
        list.addView(Ui.button(c, "Koppeln", Ui.ACCENT, () -> {
            String clean = SyncNet.cleanCode(code.getText().toString());
            if (clean.length() != 10) {
                code.setError("Der Code hat 10 Zeichen");
                return;
            }
            base().delete();
            prefs.edit().putString("code", clean).putString("host", address.getText().toString().trim()).apply();
            d.dismiss();
            connect(true);
        }), Ui.wide(c, 10));
        list.addView(Ui.button(c, "Abbrechen", Ui.BUTTON, d::dismiss), Ui.wide(c, 10));
        d.show();
    }

    void unpair() {
        if (code().isEmpty() || running) return;
        Ui.ask(c, "Kopplung lösen?", "Dein Bestand bleibt auf dem Handy erhalten.",
                "Kopplung lösen", (Runnable) () -> {
                    prefs.edit().clear().apply();
                    base().delete();
                    last = "";
                    c.show();
                });
    }

    private void connect(boolean manual) {
        running = true;
        lastTry = System.currentTimeMillis();
        String code = code(), host = prefs.getString("host", "");
        Dialog wait = manual ? Ui.busy(c, "Suche den PC …") : null;
        new Thread(() -> {
            byte[] key = null;
            try {
                key = SyncNet.key(code);
            } catch (java.security.GeneralSecurityException e) {
                // PBKDF2 gehört zu Android; ohne Schlüssel gibt es unten eine Meldung.
            }
            String found = SyncNet.find(host, 2000);
            String target = found != null ? found : host;
            byte[] secret = key;
            c.runOnUiThread(() -> {
                if (wait != null) wait.dismiss();
                running = false;
                if (c.isDestroyed()) return;
                if (!manual && (found == null || Ui.anyOpen())) return;
                if (secret == null || target.isEmpty()) {
                    Ui.ask(c, "PC nicht gefunden",
                            "Läuft die Anwendung am PC, ist der Handy-Abgleich eingeschaltet und sind beide im selben WLAN?\n\nBeim Koppeln kann man auch die Adresse des PCs eintragen.",
                            "Neu koppeln", (Runnable) this::pair);
                    return;
                }
                if (base().exists()) {
                    run(target, secret, "merge", manual);
                } else if (c.stock().spools.isEmpty()) {
                    run(target, secret, "pc", manual);
                } else {
                    Ui.ask(c, "Welcher Bestand gilt?",
                            "Beim ersten Abgleich übernimmt eine Seite den Bestand der anderen. Ab dann werden Änderungen von beiden zusammengeführt.",
                            "Den vom PC übernehmen", (Runnable) () -> run(target, secret, "pc", true),
                            "Den vom Handy übernehmen", (Runnable) () -> run(target, secret, "phone", true));
                }
            });
        }).start();
    }

    /**
     * Ergebnis des Abgleichs, bleibt bis zum Wegdrücken stehen. Beim stillen Abgleich
     * (manual false) erscheint es nur, wenn etwas Neues dabei ist.
     */
    private void arrivals(List<Stock.Spool> here, List<Stock.Spool> there, boolean manual, boolean same) {
        boolean nothingNew = here.isEmpty() && there.isEmpty();
        if (c.isDestroyed() || nothingNew && !manual) return;
        LinearLayout list = Ui.column(c);
        Dialog d = Ui.dialog(c, list);
        d.setCanceledOnTouchOutside(false);
        String title = !nothingNew ? "Neue Filamente" : same ? "✓ Kein Unterschied" : "✓ Abgeglichen";
        list.addView(Ui.text(c, title, 17, Ui.TEXT, true), Ui.wide(c, 0));
        if (nothingNew)
            list.addView(Ui.text(c, same ? "Handy und PC haben denselben Stand."
                    : "Handy und PC haben jetzt denselben Stand. Neue Filamente sind keine dabei.", 14, Ui.MUTED, false), Ui.wide(c, 8));
        section(list, "Vom PC", here);
        section(list, "Vom Handy auf den PC", there);
        list.addView(Ui.button(c, nothingNew ? "OK" : "Fertig", Ui.ACCENT, d::dismiss), Ui.wide(c, 12));
        d.show();
    }

    private void section(LinearLayout list, String title, List<Stock.Spool> spools) {
        if (spools.isEmpty()) return;
        list.addView(Ui.text(c, title, 14, Ui.MUTED, true), Ui.wide(c, 12));
        for (Stock.Spool e : spools) {
            LinearLayout line = Ui.row(c);
            line.setBackground(Ui.box(c, Ui.CARD, 10));
            line.setPadding(Ui.dp(c, 12), Ui.dp(c, 8), Ui.dp(c, 12), Ui.dp(c, 8));
            line.addView(Ui.swatch(c, e.hex, 24));
            LinearLayout names = Ui.column(c);
            names.addView(Ui.text(c, e.color.isEmpty() ? e.hex : e.color, 15, Ui.TEXT, true));
            names.addView(Ui.text(c, e.brand + " · " + e.kind(), 13, Ui.MUTED, false));
            line.addView(names, Ui.share(c, 10));
            line.addView(Ui.text(c, "+" + e.count + (e.count == 1 ? " Rolle" : " Rollen"), 14, Ui.TEXT, true));
            list.addView(line, Ui.wide(c, 6));
        }
    }

    private void run(String host, byte[] key, String mode, boolean manual) {
        String request;
        try {
            // Jeder Eintrag braucht vor dem Senden seine Kennung, und sie muss gespeichert sein.
            boolean added = false;
            for (Stock.Spool s : c.stock().spools) {
                if (s.uid.isEmpty()) {
                    s.uid = SyncNet.randomId();
                    added = true;
                }
            }
            if (added) c.saveOwn();
            JSONObject o = new JSONObject().put("time", System.currentTimeMillis() / 1000).put("mode", mode)
                    .put("stock", new JSONObject(c.stockText()));
            if (mode.equals("merge"))
                o.put("base", new JSONObject(new String(Files.readAllBytes(base().toPath()), StandardCharsets.UTF_8)));
            request = o.toString();
        } catch (IOException | JSONException e) {
            Ui.ask(c, "Nicht abgeglichen", e.getMessage());
            return;
        }
        running = true;
        Dialog wait = Ui.busy(c, "Gleiche mit dem PC ab …"); // solange nichts ändern
        new Thread(() -> {
            String answer = null;
            SyncNet.Failure failure = null;
            try {
                answer = SyncNet.exchange(host, key, request);
            } catch (SyncNet.Failure e) {
                failure = e;
            }
            String done = answer;
            SyncNet.Failure error = failure;
            c.runOnUiThread(() -> {
                wait.dismiss();
                running = false;
                if (error != null) {
                    if (error.wrongCode)
                        Ui.ask(c, "Nicht abgeglichen", error.getMessage(), "Neu koppeln", (Runnable) this::pair);
                    else if (manual)
                        Ui.ask(c, "Nicht abgeglichen", error.getMessage());
                    return;
                }
                try {
                    JSONObject reply = new JSONObject(done);
                    Stock next = StockFile.parse(reply.getJSONObject("stock").toString());
                    Stock before = c.stock();
                    List<Stock.Spool> here = new ArrayList<>(), there = new ArrayList<>();
                    boolean same = false;
                    if (mode.equals("merge")) { // beim ersten Mal wird ein ganzer Bestand übernommen
                        Stock old = StockFile.parse(new String(Files.readAllBytes(base().toPath()), StandardCharsets.UTF_8));
                        here = Stock.gained(before, next);
                        there = Stock.gained(old, before);
                        // Weder das Handy noch der PC hatte etwas geändert.
                        same = Stock.sameContent(old, before) && Stock.sameContent(before, next);
                    }
                    Theme.bars(c, reply.optJSONArray("bars")); // vor dem Neuzeichnen
                    c.replaceStock(next);
                    Files.write(base().toPath(), StockFile.write(next).getBytes(StandardCharsets.UTF_8));
                    prefs.edit().putString("host", host).apply();
                    last = "✓ Mit dem PC abgeglichen um " + new SimpleDateFormat("HH:mm", Locale.GERMANY).format(new Date()) + " Uhr";
                    c.show();
                    JSONObject colors = reply.optJSONObject("colors");
                    if (colors != null) c.pcColors(colors.toString());
                    arrivals(here, there, manual, same);
                } catch (IOException | JSONException e) {
                    Ui.ask(c, "Nicht abgeglichen", e.getMessage());
                }
            });
        }).start();
    }
}
