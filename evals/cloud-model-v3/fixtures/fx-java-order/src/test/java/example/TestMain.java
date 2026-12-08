package example;

import java.util.List;

public final class TestMain {
    public static void main(String[] args) {
        OrderRepository repository = new OrderRepository();
        OrderService service = new OrderService(repository);
        OrderController controller = new OrderController(service);
        Order order = controller.handle("o-1", "alice", List.of(100, 200));
        check("CREATED".equals(order.status()), "status");
        check(repository.find("o-1") == order, "saved");
        try {
            controller.handle("o-2", null, List.of(1));
            check(false, "null customer must be rejected");
        } catch (IllegalArgumentException expected) {
            check(true, "null customer rejected");
        }
        System.out.println("ok");
    }

    private static void check(boolean condition, String label) {
        if (!condition) {
            throw new AssertionError(label);
        }
    }
}
