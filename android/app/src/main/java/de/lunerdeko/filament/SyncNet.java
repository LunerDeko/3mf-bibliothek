package de.lunerdeko.filament;

import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.DatagramPacket;
import java.net.DatagramSocket;
import java.net.HttpURLConnection;
import java.net.InetAddress;
import java.net.InterfaceAddress;
import java.net.NetworkInterface;
import java.net.Proxy;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.SecureRandom;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;

import javax.crypto.Cipher;
import javax.crypto.SecretKeyFactory;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.PBEKeySpec;
import javax.crypto.spec.SecretKeySpec;

/** Verbindung zur PC-App, Gegenstück zu sync.go. Ohne Android, damit prüfbar. */
public class SyncNet {
    static final int PORT = 45872, FIND_PORT = 45873;

    /** Fehler mit einer Meldung, die man so anzeigen kann. */
    public static class Failure extends Exception {
        public final boolean wrongCode;

        Failure(String message, boolean wrongCode) {
            super(message);
            this.wrongCode = wrongCode;
        }
    }

    public static String cleanCode(String code) {
        return code.toUpperCase(java.util.Locale.ROOT).replaceAll("[^A-Z0-9]", "");
    }

    public static String randomId() {
        byte[] b = new byte[8];
        new SecureRandom().nextBytes(b);
        StringBuilder s = new StringBuilder();
        for (byte x : b) s.append(String.format("%02x", x & 255));
        return s.toString();
    }

    public static byte[] key(String code) throws GeneralSecurityException {
        PBEKeySpec spec = new PBEKeySpec(code.toCharArray(), "3mf-bibliothek-sync".getBytes(StandardCharsets.UTF_8), 100000, 256);
        return SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).getEncoded();
    }

    private static byte[] crypt(int mode, byte[] key, byte[] nonce, byte[] data, int from, byte[] extra) throws GeneralSecurityException {
        Cipher c = Cipher.getInstance("AES/GCM/NoPadding");
        c.init(mode, new SecretKeySpec(key, "AES"), new GCMParameterSpec(128, nonce));
        c.updateAAD(extra);
        return c.doFinal(data, from, data.length - from);
    }

    /** Sucht den PC im WLAN; die zuletzt bekannte Adresse wird mitgefragt. */
    public static String find(String last, int waitMillis) {
        try (DatagramSocket socket = new DatagramSocket()) {
            socket.setBroadcast(true);
            byte[] question = "3MF-SUCHE1".getBytes(StandardCharsets.US_ASCII);
            List<InetAddress> targets = new ArrayList<>();
            if (!last.isEmpty()) targets.add(InetAddress.getByName(last));
            targets.add(InetAddress.getByName("255.255.255.255"));
            for (NetworkInterface n : Collections.list(NetworkInterface.getNetworkInterfaces()))
                for (InterfaceAddress a : n.getInterfaceAddresses())
                    if (a.getBroadcast() != null) targets.add(a.getBroadcast());
            for (InetAddress to : targets) {
                try {
                    socket.send(new DatagramPacket(question, question.length, to, FIND_PORT));
                } catch (IOException ignored) {
                    // Nicht jede Schnittstelle erlaubt das Senden.
                }
            }
            socket.setSoTimeout(waitMillis);
            DatagramPacket answer = new DatagramPacket(new byte[64], 64);
            while (true) {
                socket.receive(answer);
                if (new String(answer.getData(), 0, answer.getLength(), StandardCharsets.US_ASCII).equals("3MF-HIER1"))
                    return answer.getAddress().getHostAddress();
            }
        } catch (IOException e) {
            return null;
        }
    }

    /** Schickt die Anfrage verschlüsselt und liefert die Antwort im Klartext. */
    public static String exchange(String host, byte[] key, String request) throws Failure {
        try {
            byte[] nonce = new byte[12];
            new SecureRandom().nextBytes(nonce);
            byte[] sealed = crypt(Cipher.ENCRYPT_MODE, key, nonce, request.getBytes(StandardCharsets.UTF_8), 0,
                    "anfrage".getBytes(StandardCharsets.UTF_8));
            HttpURLConnection c = (HttpURLConnection) new URL("http://" + host + ":" + PORT + "/sync").openConnection(Proxy.NO_PROXY);
            c.setConnectTimeout(5000);
            c.setReadTimeout(25000);
            c.setRequestMethod("POST");
            c.setDoOutput(true);
            c.setFixedLengthStreamingMode(nonce.length + sealed.length);
            try (OutputStream out = c.getOutputStream()) {
                out.write(nonce);
                out.write(sealed);
            }
            int status = c.getResponseCode();
            if (status == 403) throw new Failure("Der Kopplungscode passt nicht.", true);
            if (status == 409) throw new Failure("Am PC ist gerade ein Fenster zum Bearbeiten offen. Bitte dort schließen und erneut abgleichen.", false);
            if (status == 401) throw new Failure("Die Uhrzeit von Handy und PC weicht zu stark ab.", false);
            if (status != 200) throw new Failure("Der PC meldet einen Fehler (" + status + ").", false);
            byte[] body;
            try (InputStream in = c.getInputStream()) {
                body = in.readAllBytes();
            }
            byte[] plain = crypt(Cipher.DECRYPT_MODE, key, Arrays.copyOf(body, 12), body, 12, nonce);
            return new String(plain, StandardCharsets.UTF_8);
        } catch (IOException e) {
            throw new Failure("Der PC antwortet nicht. Läuft die Anwendung, ist der Handy-Abgleich eingeschaltet und sind beide im selben WLAN?", false);
        } catch (GeneralSecurityException | IllegalArgumentException e) {
            throw new Failure("Die Antwort vom PC ist nicht lesbar.", false);
        }
    }
}
