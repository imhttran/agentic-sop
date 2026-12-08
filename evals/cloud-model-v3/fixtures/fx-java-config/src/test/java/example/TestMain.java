package example;

import java.util.Map;

public final class TestMain {
    public static void main(String[] args) {
        Config fromDefault = Config.load(null, Map.of());
        check(fromDefault.port() == 8080, "default");
        Config fromEnv = Config.load(null, Map.of("APP_PORT", "9000"));
        check(fromEnv.port() == 9000, "env");
        System.out.println("ok");
    }

    private static void check(boolean condition, String label) {
        if (!condition) {
            throw new AssertionError(label);
        }
    }
}
