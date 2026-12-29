package de.lunerdeko.filament;

import android.app.Activity;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.IntentFilter;
import android.content.Intent;
import android.content.pm.PackageInstaller;

import org.json.JSONObject;

import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;

/** Update aus dem Ordner update/ des Repositorys, mit Prüfsumme. */
final class Updater {
    private static final String BASE = "https://raw.githubusercontent.com/LunerDeko/3mf-bibliothek/main/update/";
    private static final String STATUS = "de.lunerdeko.filament.INSTALL";
    private final Activity c;
    private boolean busy;

    Updater(Activity c) {
        this.c = c;
        c.registerReceiver(new BroadcastReceiver() {
            @Override
            public void onReceive(Context context, Intent intent) { handle(intent); }
        }, new IntentFilter(STATUS), Context.RECEIVER_NOT_EXPORTED);
    }

    private static byte[] load(String name) throws IOException {
        HttpURLConnection h = (HttpURLConnection) new URL(BASE + name).openConnection();
        h.setConnectTimeout(15000);
        h.setReadTimeout(30000);
        h.setUseCaches(false);
        try (InputStream in = h.getInputStream()) {
            byte[] data = in.readNBytes(50_000_000);
            return data;
        } finally {
            h.disconnect();
        }
    }

    private long installed() throws Exception {
        return c.getPackageManager().getPackageInfo(c.getPackageName(), 0).getLongVersionCode();
    }

    /** Beim Öffnen der App still vergleichen; ein Fenster kommt nur, wenn es etwas Neues gibt. */
    void announce() {
        if (busy) return;
        new Thread(() -> {
            try {
                JSONObject info = new JSONObject(new String(load("android.json"), StandardCharsets.UTF_8));
                if (info.getLong("versionCode") <= installed()) return;
                c.runOnUiThread(() -> {
                    // Nicht über ein offenes Fenster legen; beim nächsten Öffnen wird wieder geprüft.
                    if (busy || c.isFinishing() || Ui.anyOpen()) return;
                    Ui.ask(c, "Update verfügbar", "Version " + info.optString("versionName") + " ist da.\n\n" + info.optString("notes"),
                            "Update", (Runnable) () -> install(info));
                });
            } catch (Exception e) {
                // Ohne Internet beim Öffnen keine Meldung; der Knopf „Update“ zeigt Fehler an.
            }
        }).start();
    }

    void check() {
        if (busy) return;
        busy = true;
        new Thread(() -> {
            try {
                JSONObject info = new JSONObject(new String(load("android.json"), StandardCharsets.UTF_8));
                boolean newer = info.getLong("versionCode") > installed();
                c.runOnUiThread(() -> {
                    busy = false;
                    if (!newer) Ui.ask(c, "Du hast die neueste Version", null);
                    else Ui.ask(c, "Version " + info.optString("versionName") + " ist da", info.optString("notes"),
                            "Installieren", (Runnable) () -> install(info));
                });
            } catch (Exception e) {
                fail("Die Suche nach Updates ist fehlgeschlagen", e);
            }
        }).start();
    }

    private void fail(String title, Exception e) {
        c.runOnUiThread(() -> {
            busy = false;
            Ui.ask(c, title, e.getMessage());
        });
    }

    private void install(JSONObject info) {
        if (busy) return;
        busy = true;
        new Thread(() -> {
            try {
                byte[] apk = load(info.getString("file"));
                StringBuilder sum = new StringBuilder();
                for (byte b : MessageDigest.getInstance("SHA-256").digest(apk)) sum.append(String.format("%02x", b));
                if (!sum.toString().equalsIgnoreCase(info.getString("sha256"))) throw new IOException("Die Prüfsumme passt nicht.");
                PackageInstaller installer = c.getPackageManager().getPackageInstaller();
                PackageInstaller.SessionParams params = new PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL);
                params.setAppPackageName(c.getPackageName());
                int id = installer.createSession(params);
                try (PackageInstaller.Session session = installer.openSession(id)) {
                    try (OutputStream out = session.openWrite("app.apk", 0, apk.length)) {
                        out.write(apk);
                        session.fsync(out);
                    }
                    Intent status = new Intent(STATUS).setPackage(c.getPackageName());
                    PendingIntent pending = PendingIntent.getBroadcast(c, id, status,
                            PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_MUTABLE);
                    session.commit(pending.getIntentSender());
                }
                c.runOnUiThread(() -> busy = false);
            } catch (Exception e) {
                fail("Das Update ist fehlgeschlagen", e);
            }
        }).start();
    }

    /** Antwort des Installers. */
    private void handle(Intent intent) {
        int status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
        if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
            Intent confirm = intent.getParcelableExtra(Intent.EXTRA_INTENT);
            if (confirm != null) c.startActivity(confirm);
        } else if (status != PackageInstaller.STATUS_SUCCESS) {
            Ui.ask(c, "Das Update wurde nicht installiert", intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE));
        }
    }
}
