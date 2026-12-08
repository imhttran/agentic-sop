package example;

import java.util.HashSet;
import java.util.Set;

public final class HashContractTest {
    public static void main(String[] args) {
        Money a = new Money(100, "USD");
        Money b = new Money(100, "USD");
        if (a.hashCode() != b.hashCode()) {
            throw new AssertionError("equal objects must share a hash code");
        }
        Set<Money> set = new HashSet<>();
        set.add(a);
        if (!set.contains(b)) {
            throw new AssertionError("equal object must be found in a hash set");
        }
        System.out.println("ok");
    }
}
