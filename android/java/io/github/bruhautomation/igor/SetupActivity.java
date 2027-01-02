package io.github.bruhautomation.igor;

import android.Manifest;
import android.app.Activity;
import android.app.NotificationManager;
import android.content.ComponentName;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.PowerManager;
import android.provider.Settings;
import android.util.Log;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup.LayoutParams;
import android.view.WindowInsets;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

/** The app's one page of its own: what Android lets it do. All other settings are the panel's. */
public final class SetupActivity extends Activity {
    private static final int TEXT = 0xfff4f7f5, SOFT = 0xff9aa5a0, CARD = 0xff1c2221, GREEN = 0xff4fd6a0, GROUND = 0xff121615;

    private LinearLayout page;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        ScrollView s = new ScrollView(this);
        s.setFillViewport(true);
        s.setBackgroundColor(GROUND);
        page = new LinearLayout(this);
        page.setOrientation(LinearLayout.VERTICAL);
        LinearLayout middle = new LinearLayout(this);
        middle.setGravity(Gravity.CENTER_HORIZONTAL);
        middle.addView(page, new LinearLayout.LayoutParams(Math.min(getResources().getDisplayMetrics().widthPixels, px(560)), LayoutParams.WRAP_CONTENT));
        s.addView(middle, new ScrollView.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT));
        s.setOnApplyWindowInsetsListener((v, in) -> {
            edges(v, in);
            return in;
        });
        setContentView(s);
    }

    @SuppressWarnings("deprecation")
    private static void edges(View v, WindowInsets in) {
        v.setPadding(in.getSystemWindowInsetLeft(), in.getSystemWindowInsetTop(), in.getSystemWindowInsetRight(), in.getSystemWindowInsetBottom());
    }

    @Override protected void onResume() {
        super.onResume();
        draw();
        if (IgorService.core != null) {
            IgorService.start(this); // it may be allowed more now
            IgorService.core.facts();
        }
    }

    @Override public void onRequestPermissionsResult(int ask, String[] names, int[] given) {
        super.onRequestPermissionsResult(ask, names, given);
        // Android asks twice at most. After that only its own settings help.
        if (given.length > 0 && given[0] != PackageManager.PERMISSION_GRANTED && !shouldShowRequestPermissionRationale(names[0])) open(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, true);
        draw();
    }

    private void draw() {
        page.removeAllViews();
        page.setPadding(px(20), px(28), px(20), px(28));
        page.addView(text("Igor", 28, TEXT, true));
        page.addView(space(text("What Android lets this app do. Everything can be changed later in Android's settings.", 15, SOFT, false), 4, 20));

        boolean mic = IgorService.mic(this);
        row("Microphone", "To hear its wake word. While it is off, the panel works without a voice.", mic, () -> requestPermissions(new String[] {Manifest.permission.RECORD_AUDIO}, 1));
        if (Eye.has(false) || Eye.has(true)) {
            row("Camera", "Only if you want its pictures in Home Assistant. It stays off until you turn it on in the panel's settings.", Eye.allowed(this), () -> requestPermissions(new String[] {Manifest.permission.CAMERA}, 3));
        }
        if (Build.VERSION.SDK_INT >= 33) {
            row("Notifications", "One that stays, to turn the microphone off from anywhere.", ((NotificationManager) getSystemService(NOTIFICATION_SERVICE)).areNotificationsEnabled(),
                () -> requestPermissions(new String[] {Manifest.permission.POST_NOTIFICATIONS}, 2));
        }
        row("Run without a break", "Or Android stops the app after a while to save the battery.",
            ((PowerManager) getSystemService(POWER_SERVICE)).isIgnoringBatteryOptimizations(getPackageName()), () -> open(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, true));
        if (Build.VERSION.SDK_INT >= 29 && !Owner.is(this)) {
            row("Start after a restart", "Android calls this “appear on top”. Without it, one tap is needed after each restart.", Settings.canDrawOverlays(this), () -> open(Settings.ACTION_MANAGE_OVERLAY_PERMISSION, true));
        }
        boolean home = home();
        page.addView(space(text("Only if you want it", 15, SOFT, false), 16, 8));
        row("Be the home screen", "For a device that does nothing else. Home then opens the panel.", home, home ? "Undo" : "Choose", () -> {
            getPackageManager().setComponentEnabledSetting(new ComponentName(this, getPackageName() + ".Home"),
                home ? PackageManager.COMPONENT_ENABLED_STATE_DISABLED : PackageManager.COMPONENT_ENABLED_STATE_ENABLED, PackageManager.DONT_KILL_APP);
            if (!home) open(Settings.ACTION_HOME_SETTINGS, false);
            draw();
        });

        TextView go = button("Open the panel", true);
        go.setOnClickListener(v -> {
            Prefs.of(this).edit().putBoolean("met", true).putBoolean("demo", false).apply();
            if (IgorService.core != null) IgorService.core.again();
            startActivity(PanelActivity.open(this));
            finish();
        });
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, px(52));
        p.topMargin = px(24);
        page.addView(go, p);
        page.addView(space(text("Igor Hub, the Igor app in Home Assistant, finds this device by itself and sets it up. Without it: Settings, Devices & services. This is Igor for Android " + version() + ".", 13, SOFT, false), 14, 0));

        TextView demo = button("Try a demo without Home Assistant", false);
        demo.setOnClickListener(v -> {
            Prefs.of(this).edit().putBoolean("met", true).putBoolean("demo", true).apply();
            if (IgorService.core != null) IgorService.core.again();
            startActivity(PanelActivity.open(this));
            finish();
        });
        LinearLayout.LayoutParams dp = new LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, px(52));
        dp.topMargin = px(12);
        page.addView(demo, dp);
        page.addView(space(text("A made-up house to look around in. It ends when you leave it.", 13, SOFT, false), 10, 0));
    }

    /** Whether it is offered as a home app. */
    private boolean home() {
        return getPackageManager().getComponentEnabledSetting(new ComponentName(this, getPackageName() + ".Home")) == PackageManager.COMPONENT_ENABLED_STATE_ENABLED;
    }

    private String version() {
        try {
            return getPackageManager().getPackageInfo(getPackageName(), 0).versionName;
        } catch (PackageManager.NameNotFoundException e) {
            return "";
        }
    }

    private void open(String page, boolean mine) {
        try {
            startActivity(mine ? new Intent(page, Uri.fromParts("package", getPackageName(), null)) : new Intent(page));
        } catch (RuntimeException e) { // some makers leave the page out
            Log.w("igor", "There is no such page", e);
            try { startActivity(new Intent(Settings.ACTION_SETTINGS)); } catch (RuntimeException ignored) { }
        }
    }

    private void row(String name, String help, boolean done, Runnable go) { row(name, help, done, done ? null : "Allow", go); }

    private void row(String name, String help, boolean done, String act, Runnable go) {
        LinearLayout r = new LinearLayout(this), t = new LinearLayout(this);
        r.setGravity(Gravity.CENTER_VERTICAL);
        r.setPadding(px(18), px(14), px(14), px(14));
        r.setBackground(round(CARD, 16));
        t.setOrientation(LinearLayout.VERTICAL);
        t.addView(text(name, 17, TEXT, false));
        t.addView(space(text(help, 14, SOFT, false), 2, 0));
        r.addView(t, new LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1));
        TextView b;
        if (act == null) {
            b = text("Allowed", 15, GREEN, false);
            b.setPadding(px(14), 0, px(6), 0);
        } else {
            b = button(act, false);
            b.setOnClickListener(v -> go.run());
        }
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(LayoutParams.WRAP_CONTENT, act == null ? LayoutParams.WRAP_CONTENT : px(48));
        p.leftMargin = px(12);
        r.addView(b, p);
        LinearLayout.LayoutParams q = new LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT);
        q.bottomMargin = px(8);
        page.addView(r, q);
    }

    private TextView text(String s, int size, int color, boolean strong) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(size);
        t.setTextColor(color);
        t.setLineSpacing(0, 1.12f);
        if (strong) t.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        return t;
    }

    private TextView button(String s, boolean main) {
        TextView b = text(s, 16, main ? GROUND : TEXT, true);
        b.setGravity(Gravity.CENTER);
        b.setPadding(px(20), 0, px(20), 0);
        b.setBackground(round(main ? GREEN : 0xff2c3533, main ? 26 : 24));
        b.setFocusable(true);
        b.setClickable(true);
        b.setAccessibilityDelegate(new View.AccessibilityDelegate() {
            @Override public void onInitializeAccessibilityNodeInfo(View v, android.view.accessibility.AccessibilityNodeInfo i) {
                super.onInitializeAccessibilityNodeInfo(v, i);
                i.setClassName("android.widget.Button");
            }
        });
        return b;
    }

    private View space(View v, int above, int below) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT);
        p.topMargin = px(above);
        p.bottomMargin = px(below);
        v.setLayoutParams(p);
        return v;
    }

    private GradientDrawable round(int color, int r) {
        GradientDrawable g = new GradientDrawable();
        g.setColor(color);
        g.setCornerRadius(px(r));
        return g;
    }

    private int px(float dp) { return Math.round(dp * getResources().getDisplayMetrics().density); }
}
