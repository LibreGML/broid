package android.util;

/** JVM-only adapter for the coordinator's diagnostic logging; no other Android APIs are stubbed. */
public final class Log {
    private Log() {}

    public static int w(String tag, String message) {
        return 0;
    }

    public static int w(String tag, String message, Throwable error) {
        return 0;
    }
}
