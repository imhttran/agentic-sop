pub mod inner;

pub fn greeting() -> &str {
    let value = String::from("hello");
    &value
}

#[cfg(test)]
mod tests {
    #[test]
    fn greeting_is_hello() {
        assert_eq!(super::greeting(), "hello");
    }
}
