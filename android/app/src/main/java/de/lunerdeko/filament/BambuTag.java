package de.lunerdeko.filament;

import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.util.Arrays;
import java.util.List;
import java.util.Locale;
import java.util.Map;

import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;

/**
 * Der RFID-Chip einer Bambu-Lab-Spule (MIFARE Classic 1K), nur lesend. Aufbau und
 * Schlüsselableitung nach https://github.com/Bambu-Research-Group/RFID-Tag-Guide
 * (von der Community ermittelt, nicht von Bambu Lab). Ohne Android, damit prüfbar.
 */
final class BambuTag {
    /** Gebraucht werden die Blöcke 2, 4, 5 und 9. */
    static final int[] BLOCKS = {2, 4, 5, 9};

    private static final String SALT = "9a759cf2c4f7caff222cb9769b41bc96"; // öffentlich bekannt, kein persönlicher Schlüssel

    String type = "", detail = "", hex = "", tray = "";
    int weight;
    double diameter;

    private static byte[] mac(byte[] key, byte[]... parts) throws GeneralSecurityException {
        Mac m = Mac.getInstance("HmacSHA256");
        m.init(new SecretKeySpec(key, "HmacSHA256"));
        for (byte[] p : parts) m.update(p);
        return m.doFinal();
    }

    /** Die 16 Sektorschlüssel (Key A) zur Seriennummer des Chips: HKDF-SHA256. */
    static byte[][] keys(byte[] uid) throws GeneralSecurityException {
        byte[] salt = new byte[SALT.length() / 2];
        for (int i = 0; i < salt.length; i++) salt[i] = (byte) Integer.parseInt(SALT.substring(2 * i, 2 * i + 2), 16);
        byte[] prk = mac(salt, uid);
        byte[] out = new byte[96], last = new byte[0], info = "RFID-A\0".getBytes(StandardCharsets.US_ASCII);
        for (int n = 1, at = 0; at < out.length; n++) {
            last = mac(prk, last, info, new byte[]{(byte) n});
            int take = Math.min(last.length, out.length - at);
            System.arraycopy(last, 0, out, at, take);
            at += take;
        }
        byte[][] keys = new byte[16][];
        for (int i = 0; i < 16; i++) keys[i] = Arrays.copyOfRange(out, 6 * i, 6 * i + 6);
        return keys;
    }

    private static String ascii(byte[] b) {
        int n = 0;
        while (n < b.length && b[n] != 0) n++;
        return new String(b, 0, n, StandardCharsets.US_ASCII).trim();
    }

    /** null, wenn die Blöcke nicht nach einer Bambu-Spule aussehen. */
    static BambuTag parse(Map<Integer, byte[]> blocks) {
        for (int i : BLOCKS)
            if (blocks.get(i) == null || blocks.get(i).length != 16) return null;
        BambuTag t = new BambuTag();
        t.type = ascii(blocks.get(2));
        t.detail = ascii(blocks.get(4));
        ByteBuffer five = ByteBuffer.wrap(blocks.get(5)).order(ByteOrder.LITTLE_ENDIAN);
        t.hex = String.format(Locale.ROOT, "#%02X%02X%02X", five.get(0) & 255, five.get(1) & 255, five.get(2) & 255);
        t.weight = five.getShort(4) & 0xFFFF;
        t.diameter = Math.round(five.getFloat(8) * 100) / 100.0;
        StringBuilder tray = new StringBuilder();
        for (byte b : blocks.get(9)) tray.append(String.format(Locale.ROOT, "%02x", b & 255));
        t.tray = tray.toString();
        return t.type.isEmpty() || t.detail.isEmpty() ? null : t;
    }

    /** Die Farbe der Liste zu Sorte und Farbwert: genau, sonst ganz nah dran; sonst null. */
    LabelParser.Entry match(List<LabelParser.Entry> catalog) {
        LabelParser.Entry best = null;
        int limit = 13;
        for (LabelParser.Entry e : catalog) {
            if (!e.label.equalsIgnoreCase(detail)) continue;
            int d = distance(e.hex, hex);
            if (d < limit) {
                limit = d;
                best = e;
            }
        }
        return best;
    }

    private static int distance(String a, String b) {
        try {
            int x = Integer.parseInt(a.replace("#", ""), 16), y = Integer.parseInt(b.replace("#", ""), 16), d = 0;
            for (int s = 0; s < 24; s += 8) d += Math.abs((x >> s & 255) - (y >> s & 255));
            return d;
        } catch (NumberFormatException e) {
            return 1000;
        }
    }
}
