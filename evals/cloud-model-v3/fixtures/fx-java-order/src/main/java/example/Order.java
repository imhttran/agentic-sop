package example;

import java.util.ArrayList;
import java.util.List;

public final class Order {
    private final String id;
    private final String customer;
    private final List<Integer> items;
    private String status;

    public Order(String id, String customer, List<Integer> items) {
        this.id = id;
        this.customer = customer;
        this.items = new ArrayList<>(items);
        this.status = "NEW";
    }

    public String id() {
        return id;
    }

    public String customer() {
        return customer;
    }

    public List<Integer> items() {
        return items;
    }

    public String status() {
        return status;
    }

    public void setStatus(String status) {
        this.status = status;
    }
}
