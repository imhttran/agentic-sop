package example;

import java.util.HashMap;
import java.util.Map;

public final class OrderRepository {
    private final Map<String, Order> byId = new HashMap<>();

    public void save(Order order) {
        byId.put(order.id(), order);
    }

    public Order find(String id) {
        return byId.get(id);
    }
}
