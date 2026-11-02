package ge.mo.lin.rendercheck;

import android.app.Activity;
import android.app.Instrumentation;
import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.widget.ImageView;
import com.opensource.svgaplayer.SVGAImageView;
import com.opensource.svgaplayer.SVGAParser;
import com.opensource.svgaplayer.SVGAVideoEntity;
import java.util.Arrays;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;

/** Reads only the target's trusted bundled asset; no activities, HTTP or credentials. */
public final class NormalRenderInstrumentation extends Instrumentation {
    @Override public void onCreate(Bundle arguments) {
        super.onCreate(arguments);
        start();
    }

    @Override public void onStart() {
        Bundle result = new Bundle();
        AtomicReference<Throwable> failure = new AtomicReference<>();
        AtomicReference<SVGAVideoEntity> entity = new AtomicReference<>();
        CountDownLatch parsed = new CountDownLatch(1);
        try {
            Context context = getTargetContext();
            new SVGAParser(context).decodeFromAssets("gift_enter_combo_update_bg.svga",
                new SVGAParser.ParseCompletion() {
                    @Override public void onComplete(SVGAVideoEntity video) {
                        entity.set(video);
                        parsed.countDown();
                    }
                    @Override public void onError() {
                        failure.set(new AssertionError("Normal bundled asset decode failed"));
                        parsed.countDown();
                    }
                }, null);
            if (!parsed.await(15, TimeUnit.SECONDS)) throw new AssertionError("Decode timeout");
            if (failure.get() != null) throw failure.get();
            SVGAVideoEntity video = entity.get();
            // This bundled background contains exactly seven frames, not 49.
            if (video == null || video.getFrames() != 7) throw new AssertionError("Unexpected normal frame count");
            CountDownLatch rendered = new CountDownLatch(1);
            Handler.createAsync(Looper.getMainLooper()).post(() -> {
                SVGAImageView image = new SVGAImageView(context);
                try {
                    image.setScaleType(ImageView.ScaleType.FIT_CENTER);
                    image.layout(0, 0, 480, 160);
                    image.setVideoItem(video);
                    image.startAnimation();
                    int[] first = pixels(image, 1);
                    int[] second = pixels(image, 5);
                    int firstCount = visiblePixels(first);
                    int secondCount = visiblePixels(second);
                    if (firstCount == 0 || secondCount == 0) throw new AssertionError("Empty normal frame");
                    if (Arrays.equals(first, second)) throw new AssertionError("Frames did not change");
                    result.putInt("firstVisiblePixels", firstCount);
                    result.putInt("secondVisiblePixels", secondCount);
                    result.putInt("decodedFrames", video.getFrames());
                } catch (Throwable error) {
                    failure.set(error);
                } finally {
                    try { image.clear(); } catch (Throwable error) { failure.compareAndSet(null, error); }
                    rendered.countDown();
                }
            });
            if (!rendered.await(15, TimeUnit.SECONDS)) throw new AssertionError("Render timeout");
            if (failure.get() != null) throw failure.get();
            result.putBoolean("passed", true);
            result.putString("scope", "Only existing bundled normal animation; two Android Canvas frames");
            finish(Activity.RESULT_OK, result);
        } catch (Throwable error) {
            result.putBoolean("passed", false);
            result.putString("failure", error.getClass().getName() + ": " + error.getMessage());
            finish(Activity.RESULT_CANCELED, result);
        }
    }

    private static int[] pixels(SVGAImageView image, int frame) {
        image.stepToFrame(frame, false);
        Bitmap bitmap = Bitmap.createBitmap(480, 160, Bitmap.Config.ARGB_8888);
        try {
            image.draw(new Canvas(bitmap));
            int[] pixels = new int[480 * 160];
            bitmap.getPixels(pixels, 0, 480, 0, 0, 480, 160);
            return pixels;
        } finally {
            bitmap.recycle();
        }
    }

    private static int visiblePixels(int[] pixels) {
        int count = 0;
        for (int pixel : pixels) if ((pixel >>> 24) != 0) count++;
        return count;
    }
}
