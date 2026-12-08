package example;

public final class TestMain {
    public static void main(String[] args) {
        Money a = new Money(100, "USD");
        Money b = new Money(100, "USD");
        if (!a.equals(b)) {
            throw new AssertionError("equal values must be equal");
        }
        System.out.println("ok");
    }
}
