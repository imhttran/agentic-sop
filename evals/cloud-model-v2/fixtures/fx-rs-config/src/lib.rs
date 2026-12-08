pub mod loader;

pub use loader::{load_config, Config};

#[cfg(test)]
mod tests {
    use super::*;
    use std::env;

    #[test]
    fn test_env_precedence() {
        env::set_var("APP_PORT", "9000");
        let cfg = load_config(Some("7000"));
        assert_eq!(cfg.port, 7000);
    }

    #[test]
    fn test_env_used_when_no_override() {
        env::remove_var("APP_PORT");
        let cfg = load_config(None);
        assert_eq!(cfg.port, 9000);
    }
}
