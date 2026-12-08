package example;

import java.util.Map;

public final class Config {
    private final int port;

    private Config(int port) {
        this.port = port;
    }

    public int port() {
        return port;
    }

    public static Config load(String explicit, Map<String, String> env) {
        if (env != null && env.containsKey("APP_PORT")) {
            return new Config(Integer.parseInt(env.get("APP_PORT")));
        }
        if (explicit != null) {
            return new Config(Integer.parseInt(explicit));
        }
        return new Config(8080);
    }
}
