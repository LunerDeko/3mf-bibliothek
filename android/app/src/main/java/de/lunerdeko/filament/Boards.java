package de.lunerdeko.filament;

import java.util.ArrayList;
import java.util.List;

/** Anordnung der Plätze wie in printer.go, hier mit höheren Kacheln. Ohne Android, damit prüfbar. */
final class Boards {
    static final int TILE_W = 92, TILE_H = 150, GAP = 8, PAD = 12;
    static final int WIDE = 2 * PAD + 4 * TILE_W + 3 * GAP;

    static final class Box {
        final List<int[]> slots = new ArrayList<>(); // Platz, x, y
        int width, height;
    }

    /** 7 und 9 sind ein großer Block, sonst Vierer und der Rest. */
    static List<Integer> parts(int n) {
        List<Integer> out = new ArrayList<>();
        if (n != 7 && n != 9) for (; n > 4; n -= 4) out.add(4);
        out.add(n);
        return out;
    }

    /** n Plätze ab Nummer first; whole: die ganze Einheit, dann ist auch ein kleiner Block so breit wie ein Vierer. */
    static Box block(int n, int first, boolean square, boolean whole) {
        Box b = new Box();
        int two = 2 * TILE_H + GAP + 2 * PAD;
        if (n == 7 || n == 9) { // versetzt: 1 unten, 2 oben …
            int step = (TILE_W + GAP) / 2;
            for (int k = 0; k < n; k++)
                b.slots.add(new int[]{first + k, PAD + k * step, PAD + (k % 2 == 0 ? TILE_H + GAP : 0)});
            b.width = 2 * PAD + (n - 1) * step + TILE_W;
            b.height = two;
        } else if (square && (n == 4 || whole)) {
            for (int k = 0; k < n; k++)
                b.slots.add(new int[]{first + k, PAD + (k % 2) * (TILE_W + GAP), PAD + (k / 2) * (TILE_H + GAP)});
            b.width = 2 * PAD + 2 * TILE_W + GAP;
            b.height = two;
        } else {
            int width = 2 * PAD + n * TILE_W + (n - 1) * GAP, left = PAD;
            if (whole && n < 4) {
                left += (WIDE - width) / 2;
                width = WIDE;
            }
            for (int k = 0; k < n; k++) b.slots.add(new int[]{first + k, left + k * (TILE_W + GAP), PAD});
            b.width = width;
            b.height = TILE_H + 2 * PAD;
        }
        return b;
    }
}
