use std::env;

#[derive(Debug, PartialEq, Eq)]
pub struct Config {
    pub port: u16,
}

pub fn load_config(explicit: Option<&str>) -> Config {
    let port = explicit
        .map(|value| value.parse::<u16>())
        .transpose()
        .expect("explicit port")
        .or_else(|| env::var("APP_PORT").ok().and_then(|value| value.parse().ok()))
        .unwrap_or(8080);
    Config { port }
}
