use std::io::{self, Read};

fn main() {
    let mut markdown = String::new();
    if io::stdin().read_to_string(&mut markdown).is_ok() {
        println!("{}", notas_core::analyze_markdown(&markdown));
    }
}
