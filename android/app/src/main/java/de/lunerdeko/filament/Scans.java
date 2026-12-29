package de.lunerdeko.filament;

import android.app.Dialog;
import android.content.ContentValues;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.nfc.NfcAdapter;
import android.nfc.Tag;
import android.nfc.tech.MifareClassic;
import android.os.Bundle;
import android.provider.MediaStore;
import android.widget.LinearLayout;

import com.google.mlkit.vision.common.InputImage;
import com.google.mlkit.vision.text.TextRecognition;
import com.google.mlkit.vision.text.TextRecognizer;
import com.google.mlkit.vision.text.latin.TextRecognizerOptions;

import org.json.JSONArray;
import org.json.JSONObject;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/** Zwei Wege zum Ausfüllen: Foto des Karton-Etiketts und der Chip in der Bambu-Spule. */
final class Scans {
    static final int PHOTO = 3;

    private final MainActivity c;
    private final NfcAdapter nfc;
    private Uri photo;
    private String code = "";
    private volatile Dialog waiting; // offen, solange eine Spule gesucht wird

    Scans(MainActivity c, Bundle saved) {
        this.c = c;
        nfc = NfcAdapter.getDefaultAdapter(c);
        if (saved != null) { // Android kann die App beenden, während die Kamera offen ist
            code = saved.getString("labelCode", "");
            String uri = saved.getString("labelPhoto");
            if (uri != null) photo = Uri.parse(uri);
        }
    }

    void save(Bundle out) {
        out.putString("labelCode", code);
        if (photo != null) out.putString("labelPhoto", photo.toString());
    }

    boolean hasNfc() { return nfc != null; }

    private List<LabelParser.Entry> catalog() {
        List<LabelParser.Entry> out = new ArrayList<>();
        JSONObject brand = c.colors().optJSONObject("Bambu Lab");
        if (brand == null) return out;
        for (java.util.Iterator<String> it = brand.keys(); it.hasNext(); ) {
            String material = it.next();
            JSONArray all = brand.optJSONArray(material);
            for (int i = 0; all != null && i < all.length(); i++) {
                JSONObject series = all.optJSONObject(i);
                JSONArray list = series.optJSONArray("Colors");
                for (int k = 0; list != null && k < list.length(); k++) {
                    JSONObject color = list.optJSONObject(k);
                    out.add(new LabelParser.Entry(material, series.optString("Name"), color.optString("Name"), color.optString("Hex")));
                }
            }
        }
        return out;
    }

    private static Stock.Spool spool(String material, String label, String color, String hex, int weight, double diameter) {
        Stock.Spool s = new Stock.Spool();
        s.brand = "Bambu Lab";
        if (!material.isEmpty()) s.material = material;
        s.series = MainActivity.seriesName(s.material, label);
        s.color = color;
        s.hex = hex;
        if (weight > 0 && weight <= Stock.MAX) s.weight = s.rest = weight;
        if (diameter == 2.85) s.diameter = diameter;
        return s;
    }

    // ---- Etikett

    void photograph(String barcode) {
        code = barcode;
        ContentValues v = new ContentValues();
        v.put(MediaStore.Images.Media.DISPLAY_NAME, "filament-etikett.jpg");
        v.put(MediaStore.Images.Media.MIME_TYPE, "image/jpeg");
        v.put(MediaStore.Images.Media.RELATIVE_PATH, "Pictures/Filament");
        try {
            photo = c.getContentResolver().insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, v);
            Intent i = new Intent(MediaStore.ACTION_IMAGE_CAPTURE);
            i.putExtra(MediaStore.EXTRA_OUTPUT, photo);
            i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION | Intent.FLAG_GRANT_WRITE_URI_PERMISSION);
            c.startActivityForResult(i, PHOTO);
        } catch (Exception e) {
            discard();
            Ui.ask(c, "Die Kamera ließ sich nicht öffnen", e.getMessage());
        }
    }

    private void discard() {
        if (photo == null) return;
        try {
            c.getContentResolver().delete(photo, null, null);
        } catch (Exception ignored) {
            // Dann bleibt das Foto in der Galerie.
        }
        photo = null;
    }

    void photographed(boolean ok) {
        if (!ok || photo == null) {
            discard();
            return;
        }
        Dialog busy = Ui.busy(c, "Etikett wird gelesen …");
        try {
            InputImage image = InputImage.fromFilePath(c, photo);
            TextRecognizer reader = TextRecognition.getClient(TextRecognizerOptions.DEFAULT_OPTIONS);
            reader.process(image)
                    .addOnSuccessListener(text -> {
                        busy.dismiss();
                        discard();
                        read(text.getText());
                    })
                    .addOnFailureListener(e -> {
                        busy.dismiss();
                        discard();
                        Ui.ask(c, "Die Texterkennung ist noch nicht bereit",
                                "Beim ersten Mal lädt Android sie nach. Bitte mit Internet kurz warten und erneut versuchen.\n\n" + e.getMessage());
                    })
                    .addOnCompleteListener(done -> reader.close());
        } catch (Exception e) {
            busy.dismiss();
            discard();
            Ui.ask(c, "Das Foto ließ sich nicht lesen", e.getMessage());
        }
    }

    private void read(String text) {
        LabelParser.Result r = LabelParser.parse(text, catalog());
        String barcode = code;
        Runnable open = () -> {
            Stock.Spool fresh = r.label.isEmpty() ? new Stock.Spool()
                    : spool(r.material, r.label, r.color, r.hex, r.weight, r.diameter);
            if (!barcode.isEmpty()) fresh.barcodes.add(barcode);
            c.edit(fresh, false, null);
        };
        if (r.label.isEmpty()) {
            Ui.ask(c, "Etikett nicht erkannt", "Gerade von vorn und ohne Spiegelung klappt es am besten.",
                    "Noch einmal fotografieren", (Runnable) () -> photograph(barcode),
                    "Von Hand ausfüllen", open);
        } else if (r.hex.isEmpty()) {
            Ui.ask(c, r.label + " erkannt", "Die Farbe konnte ich nicht lesen.",
                    "Noch einmal fotografieren", (Runnable) () -> photograph(barcode),
                    "Farbe selbst wählen", open);
        } else {
            open.run();
        }
    }

    // ---- NFC

    /** Lesemodus, solange die App vorn ist: so kommt beim Berühren einer Spule kein Systemton. */
    void resume() {
        if (nfc != null)
            nfc.enableReaderMode(c, this::touched,
                    NfcAdapter.FLAG_READER_NFC_A | NfcAdapter.FLAG_READER_SKIP_NDEF_CHECK | NfcAdapter.FLAG_READER_NO_PLATFORM_SOUNDS, null);
    }

    void pause() {
        if (nfc != null) nfc.disableReaderMode(c);
    }

    void search() {
        if (!nfc.isEnabled()) {
            Ui.ask(c, "NFC ist ausgeschaltet", "Bitte NFC in den Schnelleinstellungen des Handys einschalten.");
            return;
        }
        LinearLayout box = Ui.column(c);
        Dialog d = Ui.dialog(c, box);
        box.addView(Ui.text(c, "Bambu-Spule scannen", 17, Ui.TEXT, true));
        box.addView(Ui.text(c, "Halte die Rückseite des Handys an die Mitte der Spule und bewege es langsam. Beide Seiten gehen.",
                14, Ui.MUTED, false), Ui.wide(c, 8));
        box.addView(Ui.button(c, "Abbrechen", Ui.BUTTON, d::dismiss), Ui.wide(c, 10));
        d.setOnDismissListener(x -> waiting = null);
        waiting = d;
        d.show();
    }

    /** Läuft nicht im UI-Faden. */
    private void touched(Tag tag) {
        Dialog d = waiting;
        if (d == null) return;
        BambuTag found = null;
        String problem = "Das ist kein Chip einer Bambu-Spule.";
        MifareClassic chip = MifareClassic.get(tag);
        if (chip == null) {
            if (!c.getPackageManager().hasSystemFeature("com.nxp.mifare"))
                problem = "Dein Handy kann diese Art Chip (MIFARE Classic) leider nicht lesen. Der Barcode- und Etikett-Scan geht weiterhin.";
        } else {
            try (MifareClassic open = chip) {
                open.connect();
                byte[][] keys = BambuTag.keys(tag.getId());
                Map<Integer, byte[]> blocks = new HashMap<>();
                int sector = -1;
                for (int block : BambuTag.BLOCKS) {
                    if (open.blockToSector(block) != sector) {
                        sector = open.blockToSector(block);
                        if (!open.authenticateSectorWithKeyA(sector, keys[sector])) break;
                    }
                    blocks.put(block, open.readBlock(block));
                }
                found = BambuTag.parse(blocks);
            } catch (java.io.IOException e) {
                return; // abgerutscht: der Dialog bleibt offen, einfach noch einmal halten
            } catch (Exception e) {
                problem = String.valueOf(e.getMessage());
            }
        }
        BambuTag result = found;
        String message = problem;
        c.runOnUiThread(() -> {
            if (waiting != d) return;
            d.dismiss();
            if (result == null) Ui.ask(c, "Nicht gelesen", message);
            else show(result);
        });
    }

    private void show(BambuTag t) {
        List<LabelParser.Entry> catalog = catalog();
        LabelParser.Entry e = t.match(catalog);
        String material = t.type;
        for (LabelParser.Entry x : catalog) if (x.label.equalsIgnoreCase(t.detail)) material = x.material;
        if (e == null && !java.util.Arrays.asList(MainActivity.MATERIALS).contains(material)) material = "PLA";
        Stock.Spool fresh = spool(material, t.detail, e == null ? "" : e.color, t.hex, t.weight, t.diameter);
        if (e != null) fresh.hex = e.hex;

        int rolls = 0;
        for (Stock.Spool s : c.stock().spools) if (s.sameColor(fresh)) rolls += s.count;
        Set<String> seen = c.getSharedPreferences("nfc", 0).getStringSet("trays", new HashSet<>());
        String message = fresh.weight + " g · " + fresh.hex;
        if (seen.contains(t.tray)) message += "\nDiese Spule hast du schon einmal eingetragen.";
        else if (rolls > 0) message += "\nSchon im Bestand: " + rolls + (rolls == 1 ? " Rolle" : " Rollen")
                + ". Nur anlegen, wenn diese noch nicht mitgezählt ist.";
        Ui.ask(c, t.detail + (e == null ? "" : " · " + e.color), message,
                "Als neue Rolle anlegen", (Runnable) () -> c.edit(fresh, false, () -> {
                    Set<String> next = new HashSet<>(seen);
                    next.add(t.tray);
                    c.getSharedPreferences("nfc", 0).edit().putStringSet("trays", next).apply();
                }));
    }
}
