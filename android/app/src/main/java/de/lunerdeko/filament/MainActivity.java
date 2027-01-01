package de.lunerdeko.filament;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.text.Editable;
import android.text.TextWatcher;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.widget.BaseAdapter;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ListView;
import android.widget.TextView;

import com.google.mlkit.common.MlKitException;
import com.google.mlkit.vision.barcode.common.Barcode;
import com.google.mlkit.vision.codescanner.GmsBarcodeScannerOptions;
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning;

import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.StandardCopyOption;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

public class MainActivity extends Activity {
    static final String[] MATERIALS = {"PLA", "PETG", "TPU", "ABS", "ASA", "PA", "PC", "PET", "PPA", "PPS", "PVA", "Support"};
    private static final int IMPORT = 1, EXPORT = 2;
    private static final String[] STATES = {"Alle", "Vorrätig", "Nicht vorrätig", "Knapp"};

    private Stock stock = new Stock();
    private JSONObject colors = new JSONObject();
    private String query = "", term = "", brand = "", material = "", series = "";
    private String place; // Lagerort-Filter; null: alle, "": ohne Ort, sonst Name, PRINTERS oder STORES
    private static final String PRINTERS = "#drucker", STORES = "#lager";
    private final List<String> boards = new ArrayList<>(); // Drucker, die gerade grafisch gezeigt werden
    private ListView spoolList;
    private TextView boardButton, listButton;
    private View orderRow;
    private TextView placeButton, moveButton;
    private int state;
    private final List<Groups.Row> shown = new ArrayList<>();
    private BaseAdapter adapter;
    private TextView brandButton, materialButton, stateButton, orderButton, summary, filterLine, syncInfo;
    private EditText search;
    private View drawer, scrim;
    private boolean drawerOpen, swiped;
    private float downX, downY;
    private boolean broken; // unlesbare Datei nie überschreiben
    private Updater updater;
    private Sync sync;
    private Scans scans;
    private boolean selecting;
    private final java.util.Set<Integer> checked = new java.util.HashSet<>();
    private View[] usual; // Knöpfe, die im Auswahlmodus verschwinden
    private android.animation.ValueAnimator headerSlide;
    private boolean headerShown = true;
    private View selectBar;
    private TextView selectButton, allButton, deleteButton;
    private android.window.OnBackInvokedCallback back;

    static String size(double d) { return String.format(java.util.Locale.GERMANY, "%.2f mm", d); }

    /** "PLA Matte" → "Matte", "PLA-CF" → "CF", "PA6-CF" bleibt ganz. */
    static String seriesName(String material, String name) {
        name = name.replace(" ≈", "");
        if (name.startsWith(material)) {
            String r = name.substring(material.length());
            if (r.isEmpty()) return "";
            if (r.startsWith(" ") || r.startsWith("-")) return r.substring(1);
        }
        return name;
    }

    static List<String> seriesOf(Stock stock, String material) {
        List<String> out = new ArrayList<>();
        if (material.equals("PLA")) out.addAll(List.of("Basic", "Matte"));
        if (material.equals("PETG")) out.addAll(List.of("Basic", "Matte", "HF"));
        if (material.equals("TPU")) out.add("75A");
        for (Stock.Spool s : stock.spools)
            if (s.material.equals(material) && !s.series.isEmpty() && !out.contains(s.series)) out.add(s.series);
        return out;
    }

    private File file() { return new File(getFilesDir(), "filament.json"); }

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        try (InputStream in = getAssets().open("colors.json")) {
            colors = new JSONObject(new String(in.readAllBytes(), StandardCharsets.UTF_8));
        } catch (Exception e) {
            Ui.ask(this, "Die Farblisten fehlen", e.getMessage());
        }
        try {
            if (file().exists()) stock = StockFile.parse(new String(Files.readAllBytes(file().toPath()), StandardCharsets.UTF_8));
        } catch (Exception e) {
            broken = true;
            Ui.ask(this, "Der Bestand ist nicht lesbar", e.getMessage());
        }
        Theme.apply(this);
        updater = new Updater(this);
        sync = new Sync(this);
        scans = new Scans(this, saved);
        build();
        refresh();
        sync.auto();
        if (saved == null) updater.announce();
    }

    // true, solange Kamera, Scanner oder Dateiauswahl offen sind: die Rückkehr von dort ist kein neues Öffnen.
    private boolean ownVisit;

    @Override
    protected void onRestart() {
        super.onRestart();
        if (!ownVisit) {
            sync.auto();
            updater.announce();
        }
    }

    @Override
    @SuppressWarnings("deprecation")
    public void startActivityForResult(Intent intent, int request, Bundle options) {
        ownVisit = true;
        super.startActivityForResult(intent, request, options);
    }

    @Override
    protected void onResume() {
        super.onResume();
        ownVisit = false;
        sync.shown();
        scans.resume();
    }

    @Override
    protected void onPause() {
        scans.pause();
        super.onPause();
    }

    @Override
    protected void onStop() {
        super.onStop();
        // Scanner, Kamera und Dateiauswahl zählen nicht als Verlassen.
        if (!ownVisit && !isChangingConfigurations()) sync.leaving();
    }

    @Override
    protected void onSaveInstanceState(Bundle out) {
        super.onSaveInstanceState(out);
        scans.save(out);
    }

    JSONObject colors() { return colors; }

    // Für den Abgleich mit dem PC.
    boolean broken() { return broken; }

    Stock stock() { return stock; }

    String stockText() throws org.json.JSONException { return StockFile.write(stock); }

    void saveOwn() { store(); }

    /** Der abgeglichene Stand ersetzt den eigenen; der alte bleibt als Kopie. */
    private boolean replacing; // beim Abgleich gespeichert ist keine eigene Änderung

    void replaceStock(Stock next) throws IOException {
        if (file().exists())
            Files.copy(file().toPath(), new File(getFilesDir(), "filament.json.vorher").toPath(), StandardCopyOption.REPLACE_EXISTING);
        stock = next;
        if (selecting) select(false); // die Nummern können sich geändert haben
        replacing = true;
        store();
        replacing = false;
    }

    void show() { refresh(); }

    /** Die beim Abgleich mitgeschickten Farben des PCs. */
    void pcColors(String json) {
        if (Theme.fromPc(this, json)) restyle();
    }

    private void restyle() {
        build();
        refresh();
    }

    @Override
    public void onConfigurationChanged(android.content.res.Configuration config) {
        super.onConfigurationChanged(config);
        build(); // Hoch- und Querformat sind anders aufgeteilt
        refresh();
        Ui.refit();
    }

    private int dp(int v) { return Ui.dp(this, v); }

    private void build() {
        LinearLayout root = Ui.column(this);
        root.setBackgroundColor(Ui.BACK);

        // Kopfzeile: Name und der Weg zur Seitenleiste.
        LinearLayout header = Ui.row(this);
        header.setBackgroundColor(Ui.SIDE);
        header.setPadding(dp(14), dp(10), dp(14), dp(10));
        TextView menu = Ui.button(this, "☰", Ui.BUTTON, () -> drawer(true));
        menu.setContentDescription("Seitenleiste öffnen");
        header.addView(menu);
        TextView title = Ui.text(this, "3D-Druck Bibliothek", 19, Ui.TEXT, true);
        title.setPadding(dp(12), 0, 0, 0);
        header.addView(title, Ui.share(this, 0));
        root.addView(header, Ui.wide(this, 0));
        if (headerSlide != null) headerSlide.cancel();
        headerShown = true;

        // Querformat: wie am PC links die Bedienung, rechts die Liste.
        boolean landscape = getResources().getConfiguration().orientation == android.content.res.Configuration.ORIENTATION_LANDSCAPE;
        LinearLayout area = Ui.column(this);
        area.setPadding(dp(12), dp(10), dp(12), dp(10));
        // Was gerade ausblendet, steht sichtbar auf der Hauptseite.
        filterLine = Ui.text(this, "", 13, Ui.TEXT, true);
        filterLine.setBackground(Ui.box(this, Ui.CARD, 10));
        filterLine.setPadding(dp(12), dp(10), dp(12), dp(10));
        filterLine.setSoundEffectsEnabled(false);
        filterLine.setOnClickListener(v -> clearFilters());
        LinearLayout.LayoutParams under8 = Ui.wide(this, 0);
        under8.bottomMargin = dp(8);
        LinearLayout filterRow = Ui.row(this);
        filterRow.addView(filterLine, Ui.share(this, 0));
        // In der Drucker-Ansicht sitzt „Liste“ neben dem Filter, das spart eine Zeile.
        listButton = Ui.button(this, "Liste", Ui.BUTTON, () -> pickPlace(null));
        LinearLayout.LayoutParams beside = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.MATCH_PARENT);
        beside.leftMargin = dp(8);
        filterRow.addView(listButton, beside);
        area.addView(filterRow, under8);
        summary = Ui.text(this, "", 13, Ui.MUTED, false);
        area.addView(summary, Ui.wide(this, 0));
        LinearLayout info = Ui.row(this);
        orderButton = Ui.button(this, "", Ui.BUTTON, this::orderMenu);
        info.addView(orderButton, Ui.share(this, 0));
        selectButton = Ui.button(this, "Auswählen", Ui.BUTTON, () -> select(true));
        info.addView(selectButton, Ui.share(this, 6));
        boardButton = Ui.button(this, "Drucker", Ui.BUTTON, () -> pickPlace(PRINTERS));
        info.addView(boardButton, Ui.share(this, 6));
        area.addView(info, Ui.wide(this, 8));
        orderRow = info;

        // Die Kopfzeile macht beim Runterscrollen Platz und kommt beim Hochscrollen wieder.
        ListView list = new ListView(this) {
            private float from;

            @Override
            public boolean dispatchTouchEvent(android.view.MotionEvent e) {
                float y = e.getRawY();
                if (e.getActionMasked() == android.view.MotionEvent.ACTION_DOWN) from = y;
                else if (e.getActionMasked() == android.view.MotionEvent.ACTION_MOVE && Math.abs(y - from) > dp(24)) {
                    if (y > from) slide(header, true);
                    else if (canScrollVertically(1)) slide(header, false);
                    from = y;
                }
                return super.dispatchTouchEvent(e);
            }
        };
        spoolList = list;
        list.setOnDragListener((v, event) -> { // zwischen den Karten weiterrollen
            if (event.getAction() == android.view.DragEvent.ACTION_DRAG_LOCATION) scrollWhileDragging(v, event.getY());
            return event.getLocalState() instanceof Integer;
        });
        list.setDivider(null);
        list.setSelector(new android.graphics.drawable.ColorDrawable(0));
        list.setSoundEffectsEnabled(false);
        adapter = new BaseAdapter() {
            public int getCount() { return boards.isEmpty() ? shown.size() : boards.size(); }
            public Object getItem(int i) { return boards.isEmpty() ? shown.get(i) : boards.get(i); }
            public long getItemId(int i) {
                if (!boards.isEmpty()) return -1 - i;
                return shown.get(i).spool == null ? -1 - i : shown.get(i).spool.id;
            }
            public View getView(int i, View old, ViewGroup parent) {
                if (!boards.isEmpty()) {
                    int room = parent.getWidth() - parent.getPaddingLeft() - parent.getPaddingRight();
                    return new PrinterView(MainActivity.this, stock).card(boards.get(i), room);
                }
                Groups.Row r = shown.get(i);
                return r.spool == null ? heading(r) : card(r.spool);
            }
        };
        list.setAdapter(adapter);

        // Alles zum Filament sitzt unten im Bibliotheksbereich.
        LinearLayout actions = Ui.row(this);
        actions.addView(Ui.button(this, "Importieren", Ui.BUTTON, this::pickImport), Ui.share(this, 0));
        actions.addView(Ui.button(this, "Exportieren", Ui.BUTTON, this::pickExport), Ui.share(this, 6));
        if (!landscape) area.addView(list, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
        area.addView(actions, Ui.wide(this, 8));
        TextView add = Ui.button(this, "Filament hinzufügen", Ui.ACCENT, this::addMenu);
        TextView relocate = Ui.button(this, "Umlagern: Lagerort scannen", Ui.BUTTON, () -> scanTarget(this::listPlace));
        area.addView(relocate, Ui.wide(this, 8));
        if (!landscape) area.addView(add, Ui.wide(this, 8));
        usual = new View[]{actions, relocate, add};

        // Auswahlmodus: diese Knöpfe ersetzen die üblichen.
        LinearLayout choose = Ui.column(this);
        LinearLayout both2 = Ui.row(this);
        allButton = Ui.button(this, "", Ui.BUTTON, this::checkAll);
        both2.addView(allButton, Ui.share(this, 0));
        both2.addView(Ui.button(this, "Abbrechen", Ui.BUTTON, () -> select(false)), Ui.share(this, 6));
        choose.addView(both2, Ui.wide(this, 0));
        moveButton = Ui.button(this, "", Ui.BUTTON, this::moveChecked);
        choose.addView(moveButton, Ui.wide(this, 8));
        deleteButton = Ui.button(this, "", Ui.DELETE, this::deleteChecked);
        choose.addView(deleteButton, Ui.wide(this, 8));
        selectBar = choose;
        if (!landscape) area.addView(choose, Ui.wide(this, 8));

        if (landscape) {
            android.widget.ScrollView side = new android.widget.ScrollView(this);
            side.addView(area);
            // Der grüne Knopf bleibt unten stehen, der Rest darüber scrollt.
            LinearLayout left = Ui.column(this);
            left.setBackgroundColor(Ui.SIDE);
            left.addView(side, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
            LinearLayout.LayoutParams bottom = Ui.wide(this, 6);
            bottom.setMargins(dp(12), dp(6), dp(12), dp(8));
            left.addView(add, bottom);
            LinearLayout.LayoutParams under = Ui.wide(this, 6);
            under.setMargins(dp(12), dp(6), dp(12), dp(8));
            left.addView(choose, under);
            LinearLayout both = new LinearLayout(this);
            both.addView(left, new LinearLayout.LayoutParams(dp(260), ViewGroup.LayoutParams.MATCH_PARENT));
            list.setPadding(dp(12), dp(6), dp(12), dp(6));
            both.addView(list, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.MATCH_PARENT, 1));
            root.addView(both, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
        } else {
            root.addView(area, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
        }
        // Die Seitenleiste liegt über der Hauptseite.
        android.widget.FrameLayout frame = new android.widget.FrameLayout(this);
        frame.setBackgroundColor(Ui.BACK);
        frame.setOnApplyWindowInsetsListener((v, insets) -> {
            android.graphics.Insets i = insets.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.ime() | WindowInsets.Type.displayCutout());
            v.setPadding(i.left, i.top, i.right, i.bottom);
            return WindowInsets.CONSUMED;
        });
        frame.addView(root);
        scrim = new View(this);
        scrim.setBackgroundColor(0x99000000);
        scrim.setSoundEffectsEnabled(false);
        scrim.setOnClickListener(v -> drawer(false));
        frame.addView(scrim);
        drawer = buildDrawer();
        int wide = Math.min(dp(300), (int) (getResources().getDisplayMetrics().widthPixels * 0.85));
        frame.addView(drawer, new android.widget.FrameLayout.LayoutParams(wide, ViewGroup.LayoutParams.MATCH_PARENT));
        drawer.setTranslationX(drawerOpen ? 0 : -wide);
        drawer.setVisibility(drawerOpen ? View.VISIBLE : View.INVISIBLE);
        scrim.setVisibility(drawerOpen ? View.VISIBLE : View.GONE);
        setContentView(frame);
        // Auf hellem Grund dunkle Zeichen in der Statusleiste.
        if (android.os.Build.VERSION.SDK_INT >= 30) {
            int bars = android.view.WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                    | android.view.WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
            android.view.WindowInsetsController c = getWindow().getInsetsController();
            if (c != null) c.setSystemBarsAppearance(Ui.dark(Ui.BACK) ? 0 : bars, bars);
        }
    }

    private View buildDrawer() {
        LinearLayout panel = Ui.column(this);
        panel.setBackgroundColor(Ui.SIDE);
        panel.setClickable(true); // Antippen geht nicht zur Seite darunter durch
        panel.setSoundEffectsEnabled(false);

        LinearLayout list = Ui.column(this);
        list.setPadding(dp(14), dp(14), dp(14), dp(8));
        search = Ui.field(this, query, "Suche");
        search.addTextChangedListener(new TextWatcher() {
            public void beforeTextChanged(CharSequence s, int a, int b, int c) {}
            public void onTextChanged(CharSequence s, int a, int b, int c) {}
            public void afterTextChanged(Editable s) {
                query = s.toString();
                term = query.trim().toLowerCase();
                refresh();
            }
        });
        list.addView(search, Ui.wide(this, 0));
        brandButton = Ui.button(this, "", Ui.BUTTON, this::brandMenu);
        materialButton = Ui.button(this, "", Ui.BUTTON, this::materialMenu);
        stateButton = Ui.button(this, "", Ui.BUTTON, this::stateMenu);
        placeButton = Ui.button(this, "", Ui.BUTTON, this::placeFilter);
        for (TextView b : new TextView[]{brandButton, materialButton, stateButton, placeButton}) list.addView(b, Ui.wide(this, 8));
        TextView syncButton = Ui.button(this, "Mit PC abgleichen", Ui.BUTTON, () -> sync.start());
        syncButton.setOnLongClickListener(v -> {
            sync.unpair();
            return true;
        });
        list.addView(syncButton, Ui.wide(this, 24));
        syncInfo = Ui.text(this, "", 12, Ui.MUTED, false);
        syncInfo.setSingleLine(true);
        syncInfo.setGravity(Gravity.CENTER);
        list.addView(syncInfo, Ui.wide(this, 6));
        android.widget.ScrollView scroll = new android.widget.ScrollView(this);
        scroll.addView(list);
        panel.addView(scroll, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));

        LinearLayout footer = Ui.column(this);
        footer.setPadding(dp(14), dp(6), dp(14), dp(10));
        LinearLayout both = Ui.row(this);
        both.addView(Ui.button(this, "Einstellungen", Ui.BUTTON, this::settings), Ui.share(this, 0));
        both.addView(Ui.button(this, "Update", Ui.BUTTON, () -> updater.check()), Ui.share(this, 6));
        footer.addView(both, Ui.wide(this, 0));
        TextView version = Ui.text(this, "Version " + versionName(), 12, Ui.MUTED, false);
        version.setGravity(Gravity.CENTER);
        footer.addView(version, Ui.wide(this, 8));
        panel.addView(footer, Ui.wide(this, 0));
        return panel;
    }

    private String versionName() {
        try {
            return getPackageManager().getPackageInfo(getPackageName(), 0).versionName;
        } catch (android.content.pm.PackageManager.NameNotFoundException e) {
            return "?";
        }
    }

    private void settings() {
        Ui.Sheet sheet = Ui.sheet(this);
        sheet.clear("Einstellungen");
        sheet.heading("Farbschema");
        String chosen = Theme.chosen(this);
        String[][] schemes = {{Theme.CLASSIC, "Klassisch"}, {Theme.MODERN, "Modern"},
                {Theme.PC, Theme.hasPc(this) ? "Vom PC" : "Vom PC (erst abgleichen)"}};
        for (String[] s : schemes) {
            sheet.add(s[1], s[0].equals(chosen), () -> {
                if (s[0].equals(Theme.PC) && !Theme.hasPc(this)) return;
                sheet.close();
                Theme.choose(this, s[0]);
                restyle();
            });
        }
        sheet.heading("Automatisch mit dem PC abgleichen");
        sheet.add(Sync.waitName(sync.minutes()) + "  ▾", false, () -> {
            sheet.close();
            List<Ui.Item> items = new ArrayList<>();
            for (int m : Sync.WAITS)
                items.add(new Ui.Item((m == sync.minutes() ? "✓ " : "") + Sync.waitName(m), () -> {
                    sync.setMinutes(m);
                    settings();
                }));
            Ui.menu(this, "Abgleichen nach der letzten Änderung", items);
        });
        sheet.show();
    }

    private void drawer(boolean open) {
        if (open == drawerOpen || drawer == null) return;
        drawerOpen = open;
        float away = -drawer.getLayoutParams().width;
        if (open) {
            drawer.setVisibility(View.VISIBLE);
            scrim.setVisibility(View.VISIBLE);
            scrim.setAlpha(0);
        } else {
            search.clearFocus();
            android.view.inputmethod.InputMethodManager keys = getSystemService(android.view.inputmethod.InputMethodManager.class);
            keys.hideSoftInputFromWindow(drawer.getWindowToken(), 0);
        }
        View panel = drawer, shade = scrim;
        panel.animate().translationX(open ? 0 : away).setDuration(220).withEndAction(() -> {
            if (!drawerOpen) panel.setVisibility(View.INVISIBLE);
        });
        shade.animate().alpha(open ? 1 : 0).setDuration(220).withEndAction(() -> {
            if (!drawerOpen) shade.setVisibility(View.GONE);
        });
        watchBack();
    }

    /** Wischen nach rechts öffnet die Seitenleiste, nach links schließt sie. */
    @Override
    public boolean dispatchTouchEvent(android.view.MotionEvent e) {
        if (e.getActionMasked() == android.view.MotionEvent.ACTION_DOWN) {
            downX = e.getRawX();
            downY = e.getRawY();
            swiped = false;
        } else if (swiped) {
            return true;
        } else if (e.getActionMasked() == android.view.MotionEvent.ACTION_MOVE) {
            float dx = e.getRawX() - downX, dy = e.getRawY() - downY;
            if (Math.abs(dx) > dp(56) && Math.abs(dx) > 2 * Math.abs(dy) && dx > 0 != drawerOpen) {
                swiped = true;
                drawer(dx > 0);
                // Was unter dem Finger lag, soll nicht noch als Antippen zählen.
                android.view.MotionEvent cancel = android.view.MotionEvent.obtain(e);
                cancel.setAction(android.view.MotionEvent.ACTION_CANCEL);
                super.dispatchTouchEvent(cancel);
                cancel.recycle();
                return true;
            }
        }
        return super.dispatchTouchEvent(e);
    }

    private void clearFilters() {
        brand = material = series = "";
        state = 0;
        place = null;
        search.setText(""); // lädt die Liste neu
        refresh();
    }

    /** Die Zurück-Taste schließt erst die Seitenleiste, dann die Auswahl. */
    private void watchBack() {
        if (android.os.Build.VERSION.SDK_INT < 33) return;
        boolean wanted = selecting || drawerOpen;
        if (wanted && back == null) {
            back = () -> {
                if (drawerOpen) drawer(false);
                else select(false);
            };
            getOnBackInvokedDispatcher().registerOnBackInvokedCallback(android.window.OnBackInvokedDispatcher.PRIORITY_DEFAULT, back);
        } else if (!wanted && back != null) {
            getOnBackInvokedDispatcher().unregisterOnBackInvokedCallback((android.window.OnBackInvokedCallback) back);
            back = null;
        }
    }

    /** Überschrift in der Liste: Material groß, Sorte darunter kleiner. */
    private View heading(Groups.Row r) {
        LinearLayout line = Ui.row(this);
        line.setPadding(dp(4), dp(r.main ? 14 : 8), dp(4), dp(2));
        line.setGravity(Gravity.CENTER_VERTICAL);
        line.setMinimumHeight(dp(r.main ? 48 : 40)); // groß genug zum Antippen
        TextView arrow = Ui.text(this, r.closed && term.isEmpty() ? "▸" : "▾", 18, Ui.MUTED, true);
        arrow.setGravity(Gravity.CENTER);
        line.addView(arrow, new LinearLayout.LayoutParams(dp(32), ViewGroup.LayoutParams.MATCH_PARENT));
        line.addView(Ui.text(this, r.title, r.main ? 20 : 15, r.main ? Ui.ACCENT : Ui.TEXT, true), Ui.share(this, 0));
        line.addView(Ui.text(this, r.rolls + (r.rolls == 1 ? " Rolle · " : " Rollen · ") + r.grams + " g",
                13, Ui.MUTED, false));
        // Antippen klappt ein und aus; beim Auswählen wählt die Zeile, der Pfeil klappt.
        line.setSoundEffectsEnabled(false);
        line.setOnClickListener(v -> {
            if (selecting) toggleGroup(r);
            else fold(r);
        });
        if (selecting) {
            arrow.setSoundEffectsEnabled(false);
            arrow.setOnClickListener(v -> fold(r));
        }
        if (!r.main) return line;
        LinearLayout box = Ui.column(this);
        box.addView(line);
        View rule = new View(this);
        rule.setBackgroundColor(Ui.BUTTON);
        LinearLayout.LayoutParams p = Ui.wide(this, 2);
        p.height = dp(2);
        box.addView(rule, p);
        return box;
    }

    private View card(Stock.Spool e) {
        LinearLayout outer = Ui.column(this);
        outer.setPadding(0, dp(4), 0, dp(4));
        LinearLayout box = Ui.column(this);
        box.setBackground(Ui.box(this, Ui.CARD, 12));
        box.setPadding(dp(12), dp(10), dp(12), dp(10));
        outer.addView(box);

        boolean marked = selecting && checked.contains(e.id);
        if (marked) {
            android.graphics.drawable.GradientDrawable frame = Ui.box(this, Ui.CARD, 12);
            frame.setStroke(dp(2), Ui.ACCENT);
            box.setBackground(frame);
        }
        LinearLayout top = Ui.row(this);
        if (selecting) {
            TextView check = Ui.text(this, marked ? "✓" : "", 15, Ui.on(Ui.ACCENT), true);
            check.setGravity(Gravity.CENTER);
            android.graphics.drawable.GradientDrawable square = Ui.box(this, marked ? Ui.ACCENT : Ui.CARD, 5);
            if (!marked) square.setStroke(dp(2), Ui.MUTED);
            check.setBackground(square);
            LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(dp(24), dp(24));
            p.rightMargin = dp(10);
            top.addView(check, p);
        }
        top.addView(Ui.swatch(this, e.hex, 30));
        LinearLayout names = Ui.column(this);
        names.addView(Ui.text(this, e.color.isEmpty() ? e.hex : e.color, 16, e.count == 0 ? Ui.MUTED : Ui.TEXT, true));
        names.addView(Ui.text(this, e.brand + " · " + e.kind() + " · " + size(e.diameter), 13, Ui.MUTED, false));
        if (!e.location.isEmpty()) names.addView(Ui.text(this, "📍 " + stock.placeLabel(e), 13, Ui.TEXT, false));
        if (!e.note.isEmpty()) names.addView(Ui.text(this, e.note, 13, Ui.MUTED, false));
        top.addView(names, Ui.share(this, 10));
        box.addView(top);

        LinearLayout bottom = Ui.row(this);
        LinearLayout left = Ui.column(this);
        int rest = e.count == 0 ? 0 : e.rest;
        left.addView(Ui.text(this, rest + " g / " + e.weight + " g", 13, Ui.TEXT, false));
        LinearLayout bar = Ui.row(this);
        bar.setBackground(Ui.box(this, Ui.BED, 3));
        View fill = new View(this);
        fill.setBackground(Ui.box(this, Ui.barColor(rest), 3));
        bar.addView(fill, new LinearLayout.LayoutParams(0, dp(5), rest));
        bar.addView(new View(this), new LinearLayout.LayoutParams(0, dp(5), e.weight - rest));
        left.addView(bar, Ui.wide(this, 3));
        String status = "vorrätig";
        int color = Ui.MUTED;
        if (e.count == 0) {
            status = "nicht vorrätig";
            color = Ui.WARN;
        } else if (stock.low(e)) {
            status = "⚠ wird knapp";
            color = Ui.LOW;
        } else if (e.open()) {
            status = "angebrochen";
            if (!stock.hasFull(e)) color = Ui.YELLOW; // keine volle Rolle mehr
        }
        left.addView(Ui.text(this, status, 13, color, true), Ui.wide(this, 3));
        bottom.addView(left, Ui.share(this, 0));
        if (!selecting) bottom.addView(Ui.button(this, "−", Ui.BUTTON, () -> book(e.id, -1)), margin(14));
        TextView count = Ui.text(this, String.valueOf(e.count), 16, Ui.TEXT, true);
        count.setGravity(Gravity.CENTER);
        count.setMinWidth(dp(36));
        bottom.addView(count);
        if (!selecting) bottom.addView(Ui.button(this, "+", Ui.BUTTON, () -> book(e.id, 1)), margin(0));
        box.addView(bottom, Ui.wide(this, 8));

        box.setSoundEffectsEnabled(false);
        box.setOnClickListener(v -> {
            if (!selecting) {
                edit(e, true, null);
                return;
            }
            if (!checked.remove(e.id)) checked.add(e.id);
            refresh();
        });
        box.setOnLongClickListener(v -> {
            checked.add(e.id);
            if (selecting) refresh();
            else select(true);
            return true;
        });
        return outer;
    }

    /** Beim Ziehen am oberen und unteren Rand der Liste mitrollen. */
    void scrollWhileDragging(View over, float y) {
        int[] at = new int[2], top = new int[2];
        over.getLocationOnScreen(at);
        spoolList.getLocationOnScreen(top);
        float inList = at[1] + y - top[1];
        if (inList < dp(48)) spoolList.smoothScrollBy(-dp(48), 100);
        else if (inList > spoolList.getHeight() - dp(48)) spoolList.smoothScrollBy(dp(48), 100);
    }

    /** Mehrere auswählen und gemeinsam löschen. */
    private void select(boolean on) {
        if (!on) checked.clear();
        selecting = on;
        watchBack();
        refresh();
    }

    @Override
    @SuppressWarnings("deprecation")
    public void onBackPressed() { // ältere Android-Versionen
        if (drawerOpen) drawer(false);
        else if (selecting) select(false);
        else super.onBackPressed();
    }

    /** Die angekreuzten, die auch zu sehen sind. */
    private List<Stock.Spool> checkedShown() {
        List<Stock.Spool> out = new ArrayList<>();
        for (Groups.Row r : shown) if (r.spool != null && checked.contains(r.spool.id)) out.add(r.spool);
        return out;
    }

    private int shownSpools() {
        int n = 0;
        for (Groups.Row r : shown) if (r.spool != null) n++;
        return n;
    }

    private void checkAll() {
        boolean on = checkedShown().size() < shownSpools();
        checked.clear();
        if (on) for (Groups.Row r : shown) if (r.spool != null) checked.add(r.spool.id);
        refresh();
    }

    /** Alle Einträge unter einer Überschrift. */
    private void toggleGroup(Groups.Row head) {
        List<Integer> ids = new ArrayList<>();
        for (int i = shown.indexOf(head) + 1; i > 0 && i < shown.size(); i++) {
            Groups.Row r = shown.get(i);
            if (r.spool == null) {
                if (r.main || !head.main) break;
                continue;
            }
            ids.add(r.spool.id);
        }
        if (checked.containsAll(ids)) checked.removeAll(ids);
        else checked.addAll(ids);
        refresh();
    }

    private void deleteChecked() {
        List<Stock.Spool> list = checkedShown();
        if (list.isEmpty()) return;
        StringBuilder names = new StringBuilder();
        int rolls = 0;
        for (int i = 0; i < list.size(); i++) {
            Stock.Spool e = list.get(i);
            rolls += e.count;
            if (i < 8) names.append("\n• ").append(e.brand).append(' ').append(e.kind()).append(' ').append(e.color);
        }
        if (list.size() > 8) names.append("\n… und ").append(list.size() - 8).append(" weitere");
        String entries = list.size() == 1 ? "1 Eintrag" : list.size() + " Einträge";
        Ui.ask(this, entries + " löschen?", rolls + (rolls == 1 ? " Rolle" : " Rollen") + names,
                "Löschen", (Runnable) () -> {
                    try {
                        if (file().exists()) Files.copy(file().toPath(), new File(getFilesDir(), "filament.json.vor-loeschen").toPath(),
                                StandardCopyOption.REPLACE_EXISTING);
                    } catch (IOException e) {
                        Ui.ask(this, "Nicht gelöscht", e.getMessage());
                        return;
                    }
                    for (Stock.Spool e : list) stock.delete(e.id);
                    select(false);
                    store();
                });
    }

    private LinearLayout.LayoutParams margin(int left) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(dp(44), ViewGroup.LayoutParams.WRAP_CONTENT);
        p.leftMargin = dp(left);
        return p;
    }

    /** Kopfzeile nach oben hinausschieben (gemächlich) oder wieder hereinholen (etwas schneller). */
    private void slide(View header, boolean show) {
        if (show == headerShown || header.getHeight() == 0) return;
        headerShown = show;
        if (headerSlide != null) headerSlide.cancel();
        LinearLayout.LayoutParams p = (LinearLayout.LayoutParams) header.getLayoutParams();
        headerSlide = android.animation.ValueAnimator.ofInt(p.topMargin, show ? 0 : -header.getHeight());
        headerSlide.setDuration(show ? 250 : 450);
        headerSlide.addUpdateListener(a -> {
            p.topMargin = (Integer) a.getAnimatedValue();
            header.setLayoutParams(p);
        });
        headerSlide.start();
    }

    private void addMenu() {
        // Die drei Wege stehen immer nebeneinander: so bleibt das Fenster auch beim Drehen gleich.
        LinearLayout box = Ui.column(this);
        android.app.Dialog d = Ui.dialog(this, box);
        box.addView(Ui.text(this, "Filament hinzufügen", 17, Ui.TEXT, true), Ui.wide(this, 0));
        LinearLayout ways = Ui.row(this);
        way(ways, d, "Manuell", () -> addByHand(""));
        if (scans.hasNfc()) way(ways, d, "NFC", () -> scans.search(""));
        way(ways, d, "Barcode", this::scan);
        box.addView(ways, Ui.wide(this, 10));
        box.addView(Ui.button(this, "Abbrechen", Ui.BUTTON, d::dismiss), Ui.wide(this, 10));
        d.show();
    }

    private void way(LinearLayout ways, android.app.Dialog d, String label, Runnable action) {
        ways.addView(Ui.button(this, label, Ui.ACCENT, () -> {
            d.dismiss();
            action.run();
        }), Ui.share(this, ways.getChildCount() == 0 ? 0 : 6));
    }

    /** Beginnt so der Inhalt eines QR-Codes, ist es ein Lagerort (wie qrPrefix am PC). */
    static final String PLACE_CODE = "3MF-ORT:";

    void scan() {
        scanFor(this::scanned);
    }

    /** true, solange Scanner, Kamera oder Dateiauswahl offen sind. */
    boolean visiting() { return ownVisit; }

    private void scanFor(java.util.function.Consumer<String> then) {
        GmsBarcodeScannerOptions options = new GmsBarcodeScannerOptions.Builder()
                .setBarcodeFormats(Barcode.FORMAT_EAN_13, Barcode.FORMAT_EAN_8, Barcode.FORMAT_UPC_A,
                        Barcode.FORMAT_UPC_E, Barcode.FORMAT_CODE_128, Barcode.FORMAT_QR_CODE)
                .enableAutoZoom()
                .build();
        ownVisit = true;
        GmsBarcodeScanning.getClient(this, options).startScan()
                .addOnSuccessListener(found -> {
                    String code = found.getRawValue();
                    if (code != null && !code.isEmpty()) then.accept(code);
                })
                .addOnFailureListener(e -> {
                    // Nur melden, was wirklich am Scanner liegt. Abbrechen kommt je nach Weg mit
                    // unterschiedlichen Fehlernummern an und ist kein Fehler.
                    if (e instanceof MlKitException && !scannerBroken(((MlKitException) e).getErrorCode())) return;
                    Ui.ask(this, "Der Scanner ist noch nicht bereit",
                            "Beim ersten Mal lädt Android ihn nach. Bitte mit Internet kurz warten und erneut scannen.\n\n" + e.getMessage());
                });
    }

    private static boolean scannerBroken(int code) {
        return code == MlKitException.UNAVAILABLE
                || code == MlKitException.CODE_SCANNER_UNAVAILABLE
                || code == MlKitException.CODE_SCANNER_CAMERA_PERMISSION_NOT_GRANTED
                || code == MlKitException.CODE_SCANNER_PIPELINE_INITIALIZATION_ERROR
                || code == MlKitException.CODE_SCANNER_GOOGLE_PLAY_SERVICES_VERSION_TOO_OLD;
    }

    /** Lagerort: umlagern. Bekannter Barcode: einlagern. Unbekannter: einmal anlernen. */
    private void scanned(String code) {
        if (code.startsWith(PLACE_CODE)) {
            String place = placeOf(code);
            if (place != null) listPlace(place);
            return;
        }
        Stock.Spool known = stock.byBarcode(code);
        if (known != null) {
            bookScanned(known.id, code);
            return;
        }
        Ui.ask(this, "Neuer Barcode", code,
                "Etikett fotografieren", (Runnable) () -> scans.photograph(code),
                "Von Hand anlegen", (Runnable) () -> {
                    Stock.Spool fresh = new Stock.Spool();
                    fresh.barcodes.add(code);
                    edit(fresh, false, this::scan);
                },
                "Vorhandenem zuordnen", (Runnable) () -> assignMenu(code));
    }

    private static String spoolName(Stock.Spool e) {
        return (e.color.isEmpty() ? e.hex : e.color) + "\n" + e.brand + " · " + e.kind();
    }

    /** Einlagern heißt immer: neue Rollen. */
    private void bookScanned(int id, String code) {
        int i = stock.index(id);
        if (i < 0) return;
        Stock.Spool e = stock.spools.get(i);
        Ui.ask(this, "Einlagern", spoolName(e) + "\n\nEine neue Rolle: jetzt den Code der Box oder des Druckers scannen.",
                "Lagerort scannen", (Runnable) () -> scanTarget(place -> book(id, 1, place)),
                "Mehrere Rollen …", (Runnable) () -> {
                    List<Ui.Item> items = new ArrayList<>();
                    for (int n : new int[]{2, 3, 4, 5, 6, 8, 10, 12})
                        items.add(new Ui.Item(n + " Rollen", () -> scanTarget(place -> book(id, n, place))));
                    Ui.menu(this, "Wie viele neue Rollen?", items);
                },
                "Ohne Lagerort einbuchen", (Runnable) () -> book(id, 1, "", 0));
    }

    /** Der Inhalt eines Lagerort-Codes, null (mit Meldung): keiner von hier. */
    private String placeOf(String code) {
        if (!code.startsWith(PLACE_CODE)) {
            Ui.ask(this, "Das ist kein Lagerort", "Bitte den QR-Code der Box oder des Druckers scannen.");
            return null;
        }
        String place = code.substring(PLACE_CODE.length());
        if (!stock.places().contains(place)) {
            Ui.ask(this, "Unbekannter Lagerort", "„" + place + "“ gibt es nicht. Wurde er umbenannt, bitte abgleichen und den Code am PC neu drucken.");
            return null;
        }
        return place;
    }

    private void scanTarget(java.util.function.Consumer<String> then) {
        scanFor(code -> {
            String place = placeOf(code);
            if (place != null) then.accept(place);
        });
    }

    /** Bei einem Drucker folgt die Wahl des Platzes, sonst geht es mit Platz 0 weiter. */
    private void pickSlot(String place, java.util.function.IntConsumer then) {
        if (!stock.isPrinter(place) || stock.capacity(place) <= 0) {
            then.accept(0);
            return;
        }
        List<Ui.Item> items = new ArrayList<>();
        for (int n = 1; n <= stock.capacity(place); n++) {
            int slot = n;
            Stock.Spool there = stock.occupant(place, n);
            String label = "Platz " + stock.slotName(place, n) + "  ·  "
                    + (there == null ? "leer" : (there.color.isEmpty() ? there.hex : there.color) + " " + there.kind());
            items.add(new Ui.Item(label, there == null ? null : there.hex, () -> then.accept(slot)));
        }
        items.add(new Ui.Item("Ohne bestimmten Platz", () -> then.accept(0)));
        Ui.menu(this, place, items);
    }

    private void book(int id, int n, String place) {
        pickSlot(place, slot -> book(id, n, place, slot));
    }

    private void book(int id, int n, String place, int slot) {
        Stock before = copyOfStock();
        int at = stock.addAt(id, n, place, System.currentTimeMillis() / 1000);
        int i = stock.index(at);
        if (i < 0) return;
        if (slot > 0) at = stock.place(at, place, slot);
        stock.fillSlots(place);
        i = stock.index(at);
        Stock.Spool now = i < 0 ? null : stock.spools.get(i);
        if (now != null) unfold(Groups.keys(now));
        store();
        if (now == null || broken) return;
        done("✓ " + (n == 1 ? "1 Rolle" : n + " Rollen") + " eingelagert", spoolName(now) + "\n→ " + placeText(place), before);
    }

    private void done(String title, String message, Stock before) {
        Ui.ask(this, title, message,
                "Nächsten scannen", (Runnable) this::scan,
                "Rückgängig", (Runnable) () -> {
                    if (before != null) stock = before;
                    store();
                });
    }

    /** Umlagern: was an diesem Ort liegt. */
    private void listPlace(String place) {
        List<Stock.Spool> found = new ArrayList<>(stock.spools);
        found.removeIf(e -> e.count == 0 || !e.location.equals(place));
        if (found.isEmpty()) {
            Ui.ask(this, place, "Hier liegt keine Rolle.");
            return;
        }
        found.sort(Comparator.comparing((Stock.Spool e) -> e.slot).thenComparing(e -> (e.kind() + " " + e.color).toLowerCase()));
        List<Ui.Item> items = new ArrayList<>();
        for (Stock.Spool e : found) {
            String extra = (e.slot > 0 ? "Platz " + stock.slotName(place, e.slot) + " · " : "")
                    + (e.count > 1 ? e.count + " Rollen" : e.rest + " g");
            items.add(new Ui.Item(spoolName(e) + " · " + extra, e.hex, () -> confirmMove(e.id, place)));
        }
        Ui.menu(this, "Aus „" + place + "“ umlagern", items);
    }

    private void confirmMove(int id, String from) {
        int i = stock.index(id);
        if (i < 0) return;
        Stock.Spool e = stock.spools.get(i);
        String text = spoolName(e) + "\n\nAus „" + from + "“ umlagern? Danach den Zielort scannen.";
        Runnable one = () -> scanTarget(to -> pickSlot(to, slot -> move(id, 1, from, to, slot)));
        if (e.count <= 1) {
            Ui.ask(this, "Umlagern", text, "Zielort scannen", one);
            return;
        }
        int all = e.count;
        Ui.ask(this, "Umlagern", text,
                "Eine Rolle", one,
                "Alle " + all + " Rollen", (Runnable) () -> scanTarget(to -> move(id, all, from, to, 0)));
    }

    private void move(int id, int n, String from, String to, int slot) {
        int i = stock.index(id);
        if (i < 0) return;
        Stock.Spool e = stock.spools.get(i);
        if (from.equals(to) && (slot == 0 || slot == e.slot)) {
            Ui.ask(this, "Nichts verschoben", "Die Rolle liegt schon in „" + to + "“.");
            return;
        }
        String name = spoolName(e);
        Stock before = copyOfStock();
        if (slot > 0) stock.place(id, to, slot);
        else stock.move(id, n, to);
        stock.fillSlots(to);
        store();
        if (broken) return;
        done("✓ Umgelagert", name + "\n" + from + " → " + to, before);
    }

    private Stock copyOfStock() {
        try {
            return StockFile.parse(StockFile.write(stock));
        } catch (org.json.JSONException e) {
            return null;
        }
    }

    private void assignMenu(String code) {
        List<Stock.Spool> sorted = new ArrayList<>(stock.spools);
        sorted.sort(Comparator.comparing((Stock.Spool e) -> (e.brand + " " + e.kind() + " " + e.color).toLowerCase()));
        if (sorted.isEmpty()) {
            Ui.ask(this, "Noch keine Filamente vorhanden", null);
            return;
        }
        List<Ui.Item> items = new ArrayList<>();
        for (Stock.Spool e : sorted) {
            String rest = e.open() ? " · " + e.rest + " g" : "";
            items.add(new Ui.Item(e.color + "\n" + e.brand + " · " + e.kind() + rest, e.hex, () -> {
                stock.assign(e.id, code);
                store();
                Ui.ask(this, "Barcode gemerkt", e.brand + " " + e.kind() + " " + e.color,
                        "Eine Rolle einbuchen", (Runnable) () -> bookScanned(e.id, code));
            }));
        }
        Ui.menu(this, "Zu welchem Filament?", items);
    }

    private void book(int id, int n) {
        stock.add(id, n);
        store();
    }

    /** Von Hand eintragen, eins nach dem anderen, bis „Abbrechen“. */
    private void addByHand(String done) {
        edit(new Stock.Spool(), false, () -> addByHand(added()), done);
    }

    private Stock.Spool lastSaved;

    /** Rückmeldung zum zuletzt Gespeicherten. */
    String added() {
        return lastSaved == null ? "" : "✓ " + lastSaved.color + " (" + lastSaved.kind() + ") gespeichert";
    }

    /** Anlegen oder ändern; Neues rückt in der Liste nach oben. */
    void save(Stock.Spool e) {
        if (e.id == 0) e.added = System.currentTimeMillis() / 1000;
        int i = stock.index(e.id);
        if (e.id != 0 && i >= 0 && !stock.spools.get(i).location.equals(e.location)) e.slot = 0;
        // Neuer Ort bei mehreren Rollen: alle oder nur eine?
        if (e.id != 0 && i >= 0 && e.count > 1 && !stock.spools.get(i).location.equals(e.location)) {
            String old = stock.spools.get(i).location, next = e.location;
            int oldSlot = stock.spools.get(i).slot;
            Ui.ask(this, "Lagerort", "Sollen alle " + e.count + " Rollen nach „" + placeText(next) + "“ oder nur eine?",
                    "Alle " + e.count, (Runnable) () -> finishSave(e),
                    "Nur eine", (Runnable) () -> {
                        e.location = old;
                        e.slot = oldSlot;
                        int id = stock.put(e);
                        stock.move(id, 1, next);
                        stock.fillSlots(next);
                        unfold(Groups.keys(e));
                        store();
                    });
            return;
        }
        finishSave(e);
    }

    private void finishSave(Stock.Spool e) {
        stock.put(e);
        stock.fillSlots(e.location);
        unfold(Groups.keys(e));
        store();
        lastSaved = e;
    }

    /** then läuft nach dem Speichern (darf null sein). */
    void edit(Stock.Spool e, boolean existing, Runnable then) {
        edit(e, existing, then, "");
    }

    private void edit(Stock.Spool e, boolean existing, Runnable then, String done) {
        SpoolForm form = new SpoolForm(this, stock, colors, e, out -> {
            save(out);
            if (then != null) then.run();
        }, existing ? () -> {
            stock.delete(e.id);
            store();
        } : null);
        form.done = done;
        form.show();
    }

    private void store() {
        if (broken) {
            Ui.ask(this, "Nicht gespeichert", "Die vorhandene Datei ist nicht lesbar. Bitte erst einen Bestand importieren.");
        } else {
            try {
                File tmp = new File(getFilesDir(), "filament.json.neu");
                try (FileOutputStream out = new FileOutputStream(tmp)) {
                    out.write(StockFile.write(stock).getBytes(StandardCharsets.UTF_8));
                }
                Files.move(tmp.toPath(), file().toPath(), StandardCopyOption.REPLACE_EXISTING, StandardCopyOption.ATOMIC_MOVE);
                if (!replacing && sync != null) sync.changed();
            } catch (Exception e) {
                Ui.ask(this, "Der Bestand konnte nicht gespeichert werden", e.getMessage());
            }
        }
        refresh();
    }

    private void refresh() {
        if (adapter == null) return;
        List<Stock.Spool> found = new ArrayList<>();
        int rolls = 0, grams = 0;
        for (Stock.Spool e : stock.spools) {
            String all = (e.brand + " " + e.kind() + " " + e.color + " " + e.note + " " + e.location + " " + e.hex + " " + String.join(" ", e.barcodes)).toLowerCase();
            if (!all.contains(term) || (!brand.isEmpty() && !e.brand.equalsIgnoreCase(brand))
                    || (!material.isEmpty() && !e.material.equals(material)) || (!series.isEmpty() && !e.series.equals(series))
                    || !atPlace(e)
                    || (state == 1 && e.count == 0) || (state == 2 && e.count > 0) || (state == 3 && !stock.low(e))) continue;
            found.add(e);
            rolls += e.count;
            grams += e.grams();
        }
        shown.clear();
        shown.addAll(byMaterial() ? Groups.of(found, MATERIALS, term.isEmpty() ? closed() : java.util.Set.of()) : Groups.recent(found));
        boards.clear();
        if (PRINTERS.equals(place)) boards.addAll(stock.printers());
        else if (place != null && !place.isEmpty() && !place.equals(STORES) && stock.places().contains(place) && stock.isPrinter(place))
            boards.add(place);
        if (selecting) boards.clear();
        orderButton.setText(byMaterial() ? "Material ⇅" : "Neueste ⇅");
        brandButton.setText(brand.isEmpty() ? "Marke ▾" : brand);
        materialButton.setText(material.isEmpty() ? "Material ▾" : (material + " " + series).trim());
        stateButton.setText(state == 0 ? "Bestand ▾" : STATES[state]);
        placeButton.setText(place == null ? "Lagerort ▾" : placeText(place));
        summary.setSingleLine(!stock.spools.isEmpty());
        summary.setText(stock.spools.isEmpty() ? "Noch leer. Tippe auf „Importieren“ und wähle deine filament.json vom PC."
                : found.size() + " Einträge · " + rolls + " Rollen · " + grams + " g");
        syncInfo.setText(sync.status());
        List<String> active = new ArrayList<>();
        if (!brand.isEmpty()) active.add(brand);
        if (!material.isEmpty()) active.add((material + " " + series).trim());
        if (state != 0) active.add(STATES[state]);
        if (place != null) active.add(placeText(place));
        if (!term.isEmpty()) active.add("„" + query.trim() + "“");
        orderButton.setVisibility(boards.isEmpty() ? View.VISIBLE : View.GONE);
        boardButton.setVisibility(selecting || stock.spools.isEmpty() ? View.GONE : View.VISIBLE);
        listButton.setVisibility(boards.isEmpty() ? View.GONE : View.VISIBLE);
        orderRow.setVisibility(boards.isEmpty() ? View.VISIBLE : View.GONE);
        summary.setVisibility(boards.isEmpty() ? View.VISIBLE : View.GONE);
        filterLine.setVisibility(active.isEmpty() ? View.GONE : View.VISIBLE);
        filterLine.setText("Gefiltert: " + String.join(" · ", active) + "   ✕");
        for (View v : usual) v.setVisibility(selecting ? View.GONE : View.VISIBLE);
        selectBar.setVisibility(selecting ? View.VISIBLE : View.GONE);
        selectButton.setVisibility(selecting || !boards.isEmpty() || shown.isEmpty() ? View.GONE : View.VISIBLE);
        if (selecting) {
            int n = checkedShown().size();
            allButton.setText(n > 0 && n == shownSpools() ? "Keine auswählen" : "Alle auswählen");
            deleteButton.setText(n == 0 ? "Löschen" : "Löschen (" + n + ")");
            deleteButton.setAlpha(n == 0 ? 0.4f : 1f);
            moveButton.setText(n == 0 ? "Verlegen" : "Verlegen (" + n + ")");
            moveButton.setAlpha(n == 0 ? 0.4f : 1f);
            summary.setText(n == 0 ? "Antippen zum Auswählen" : n + " ausgewählt");
        }
        adapter.notifyDataSetChanged();
    }

    private void brandMenu() {
        List<Ui.Item> items = new ArrayList<>();
        items.add(new Ui.Item("Alle", () -> pickBrand("")));
        for (String b : stock.brands()) items.add(new Ui.Item(b, () -> pickBrand(b)));
        Ui.menu(this, "Marke", items);
    }

    private void pickBrand(String b) {
        brand = b;
        refresh();
    }

    private void materialMenu() {
        materialMenu(Ui.sheet(this), material);
    }

    /** Antippen zeigt alles vom Material und klappt seine Sorten auf, ein zweites Mal schließt. */
    private void materialMenu(Ui.Sheet sheet, String unfolded) {
        sheet.clear("Material");
        sheet.add("Alle", material.isEmpty(), () -> {
            pickMaterial("", "");
            sheet.close();
        });
        for (String m : MATERIALS) {
            if (stock.spools.stream().noneMatch(s -> s.material.equals(m))) continue;
            List<String> kinds = seriesOf(stock, m);
            boolean open = m.equals(unfolded) && !kinds.isEmpty();
            String arrow = kinds.isEmpty() ? "" : open ? "  ▴" : "  ▾";
            sheet.add(m + arrow, m.equals(material) && series.isEmpty(), () -> {
                pickMaterial(m, "");
                if (open || kinds.isEmpty()) sheet.close();
                else materialMenu(sheet, m);
            });
            if (!open) continue;
            for (String s : kinds)
                sheet.add("      " + s, m.equals(material) && s.equals(series), () -> {
                    pickMaterial(m, s);
                    sheet.close();
                });
        }
        sheet.show();
    }

    private void pickMaterial(String m, String s) {
        material = m;
        series = s;
        if (!s.isEmpty()) unfold(m, m + "/" + s);
        else if (!m.isEmpty()) unfold(m);
        refresh();
    }

    private java.util.Set<String> closed() { return getPreferences(0).getStringSet("closed", java.util.Set.of()); }

    private void setClosed(java.util.Set<String> keys) { getPreferences(0).edit().putStringSet("closed", keys).apply(); }

    private void fold(Groups.Row head) {
        if (!term.isEmpty()) return; // Suchtreffer werden immer gezeigt
        java.util.Set<String> keys = new java.util.HashSet<>(closed());
        if (!keys.remove(head.key)) keys.add(head.key);
        setClosed(keys);
        refresh();
    }

    /** Aufklappen, was gerade gezeigt werden soll. */
    private void unfold(String... open) {
        java.util.Set<String> keys = new java.util.HashSet<>(closed());
        if (keys.removeAll(java.util.Arrays.asList(open))) setClosed(keys);
    }

    private boolean byMaterial() { return getPreferences(0).getBoolean("byMaterial", false); }

    private void orderMenu() {
        Ui.menu(this, "Sortieren nach", List.of(
                new Ui.Item("Zuletzt hinzugefügt", () -> pickOrder(false)),
                new Ui.Item("Material und Sorte", () -> pickOrder(true))));
    }

    private void pickOrder(boolean byMaterial) {
        getPreferences(0).edit().putBoolean("byMaterial", byMaterial).apply();
        refresh();
    }

    static String placeText(String p) {
        if (p.equals(PRINTERS)) return "Drucker";
        if (p.equals(STORES)) return "Lager";
        return p.isEmpty() ? "Kein Ort" : p;
    }

    private boolean atPlace(Stock.Spool e) {
        if (place == null) return true;
        if (place.equals(PRINTERS)) return !e.location.isEmpty() && stock.isPrinter(e.location);
        if (place.equals(STORES)) return e.location.isEmpty() || !stock.isPrinter(e.location);
        return e.location.equals(place);
    }

    static void placeMenu(Activity c, Stock stock, java.util.function.Consumer<String> pick) {
        List<Ui.Item> items = new ArrayList<>();
        for (String p : stock.places()) items.add(new Ui.Item(p, () -> pick.accept(p)));
        items.add(new Ui.Item("Kein Ort", () -> pick.accept("")));
        Ui.menu(c, "Lagerort", items);
    }

    private void placeFilter() {
        List<Ui.Item> items = new ArrayList<>();
        items.add(new Ui.Item("Alle", () -> pickPlace(null)));
        items.add(new Ui.Item("Drucker", () -> pickPlace(PRINTERS)));
        for (String p : stock.printers()) items.add(new Ui.Item("      " + p, () -> pickPlace(p)));
        items.add(new Ui.Item("Lager", () -> pickPlace(STORES)));
        for (String p : stock.stores()) items.add(new Ui.Item("      " + p, () -> pickPlace(p)));
        items.add(new Ui.Item("      Ohne Ort", () -> pickPlace("")));
        Ui.menu(this, "Lagerort", items);
    }

    private void pickPlace(String p) {
        place = p;
        refresh();
    }

    private void moveChecked() {
        List<Stock.Spool> list = checkedShown();
        if (list.isEmpty()) return;
        placeMenu(this, stock, p -> {
            for (Stock.Spool e : list) stock.move(e.id, Math.max(1, e.count), p);
            stock.fillSlots(p);
            select(false);
            store();
        });
    }

    private void stateMenu() {
        List<Ui.Item> items = new ArrayList<>();
        for (int i = 0; i < STATES.length; i++) {
            int chosen = i;
            items.add(new Ui.Item(STATES[i], () -> {
                state = chosen;
                refresh();
            }));
        }
        Ui.menu(this, "Bestand", items);
    }

    private void pickImport() {
        Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*");
        startActivityForResult(i, IMPORT);
    }

    private void pickExport() {
        Intent i = new Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE)
                .setType("application/json").putExtra(Intent.EXTRA_TITLE, "filament.json");
        startActivityForResult(i, EXPORT);
    }

    @Override
    protected void onActivityResult(int request, int result, Intent data) {
        if (request == Scans.PHOTO) {
            scans.photographed(result == RESULT_OK);
            return;
        }
        if (result != RESULT_OK || data == null || data.getData() == null) return;
        Uri uri = data.getData();
        try {
            if (request == EXPORT) {
                try (OutputStream out = getContentResolver().openOutputStream(uri, "wt")) {
                    out.write(StockFile.write(stock).getBytes(StandardCharsets.UTF_8));
                }
                Ui.ask(this, "Exportiert", null);
            } else if (request == IMPORT) {
                Stock in;
                try (InputStream stream = getContentResolver().openInputStream(uri)) {
                    byte[] bytes = stream.readNBytes(5_000_000);
                    in = StockFile.parse(new String(bytes, StandardCharsets.UTF_8));
                }
                Ui.ask(this, in.spools.size() + " Einträge gefunden", "Zum Bestand hinzufügen oder ihn ersetzen?",
                        "Hinzufügen", (Runnable) () -> merge(in, false),
                        "Ersetzen", (Runnable) () -> merge(in, true));
            }
        } catch (IOException | org.json.JSONException | RuntimeException e) {
            Ui.ask(this, "Das hat nicht geklappt", e.getMessage());
        }
    }

    private void merge(Stock in, boolean replace) {
        if (replace || broken) {
            stock = new Stock();
            broken = false;
        }
        for (String p : in.ownPlaces) if (!Stock.containsFold(stock.places(), p)) {
            if (stock.ownPlaces.isEmpty()) stock.ownPlaces.addAll(stock.places());
            stock.ownPlaces.add(p);
        }
        for (String b : in.ownBrands) if (!Stock.containsFold(stock.brands(), b)) stock.ownBrands.add(b);
        for (java.util.Map.Entry<String, Stock.PlaceInfo> p : in.placeInfo.entrySet()) stock.placeInfo.putIfAbsent(p.getKey(), p.getValue());
        for (Stock.Spool e : in.spools) {
            e.id = 0;
            e.slot = 0;
            stock.put(e);
        }
        store();
    }
}
