# Wire's enum adapter resolves this generated entry point reflectively.
-keepclassmembers enum com.opensource.svgaplayer.proto.** {
    public static ** fromValue(int);
}
