package example;

import java.util.List;

public final class OrderService {
    private final OrderRepository repository;

    public OrderService(OrderRepository repository) {
        this.repository = repository;
    }

    public Order create(String id, String customer, List<Integer> items) {
        if (id == null || id.isBlank()) {
            throw new IllegalArgumentException("id is required");
        }
        if (customer == null || customer.isBlank()) {
            throw new IllegalArgumentException("customer is required");
        }
        if (items == null) {
            throw new IllegalArgumentException("items are required");
        }
        Order order = new Order(id, customer, items);
        order.setStatus("CREATED");
        repository.save(order);
        return order;
    }
}
