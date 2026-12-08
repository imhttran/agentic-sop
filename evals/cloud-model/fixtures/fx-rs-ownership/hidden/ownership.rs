#[test]
fn greeting_is_hello() {
    assert_eq!(fx_rs_ownership::greeting(), "hello");
}

#[test]
fn helper_is_stable() {
    assert_eq!(fx_rs_ownership::inner::helper(), 42);
}
