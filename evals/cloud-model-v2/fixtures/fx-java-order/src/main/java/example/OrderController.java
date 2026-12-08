package example;

import java.util.List;

public final class OrderController {
    private final OrderService service;

    public OrderController(OrderService service) {
        this.service = service;
    }

    public Order handle(String id, String customer, List<Integer> items) {
        return service.create(id, customer, items);
    }
}
