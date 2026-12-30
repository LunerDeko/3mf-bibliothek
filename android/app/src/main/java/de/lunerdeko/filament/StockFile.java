package de.lunerdeko.filament;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/** filament.json im selben Format wie auf dem PC. */
final class StockFile {
    static Stock parse(String text) throws JSONException {
        if (text.startsWith("\uFEFF")) text = text.substring(1);
        JSONObject root = new JSONObject(text);
        Stock stock = new Stock();
        JSONArray brands = root.optJSONArray("brands");
        for (int i = 0; brands != null && i < brands.length(); i++) stock.ownBrands.add(brands.getString(i));
        JSONArray places = root.optJSONArray("places");
        for (int i = 0; places != null && i < places.length(); i++) stock.ownPlaces.add(places.getString(i));
        if (!root.has("spools")) throw new JSONException("Keine Spulen in der Datei");
        JSONArray list = root.optJSONArray("spools");
        for (int i = 0; list != null && i < list.length(); i++) {
            JSONObject o = list.getJSONObject(i);
            Stock.Spool s = new Stock.Spool();
            s.id = o.optInt("id");
            s.brand = o.optString("brand");
            s.material = o.optString("material");
            s.series = o.optString("series");
            s.color = o.optString("color");
            s.hex = o.optString("hex");
            s.diameter = o.optDouble("diameter", 1.75);
            s.weight = o.optInt("weight_g", 1000);
            s.rest = o.optInt("rest_g", s.weight);
            s.count = o.optInt("count");
            s.note = o.optString("note");
            s.uid = o.optString("uid");
            s.added = o.optLong("added");
            s.location = o.optString("location");
            JSONArray codes = o.optJSONArray("barcodes");
            for (int c = 0; codes != null && c < codes.length(); c++) s.barcodes.add(codes.getString(c));
            s.normalize();
            stock.spools.add(s);
        }
        return stock;
    }

    static String write(Stock stock) throws JSONException {
        JSONArray list = new JSONArray();
        for (Stock.Spool s : stock.spools) {
            JSONObject o = new JSONObject()
                    .put("id", s.id).put("brand", s.brand).put("material", s.material)
                    .put("color", s.color).put("hex", s.hex).put("diameter", s.diameter)
                    .put("weight_g", s.weight).put("rest_g", s.rest).put("count", s.count);
            if (!s.series.isEmpty()) o.put("series", s.series);
            if (!s.note.isEmpty()) o.put("note", s.note);
            if (!s.uid.isEmpty()) o.put("uid", s.uid);
            if (s.added > 0) o.put("added", s.added);
            if (!s.location.isEmpty()) o.put("location", s.location);
            if (!s.barcodes.isEmpty()) o.put("barcodes", new JSONArray(s.barcodes));
            list.put(o);
        }
        JSONObject root = new JSONObject().put("spools", list);
        if (!stock.ownBrands.isEmpty()) root.put("brands", new JSONArray(stock.ownBrands));
        if (!stock.ownPlaces.isEmpty()) root.put("places", new JSONArray(stock.ownPlaces));
        return root.toString(2);
    }
}
