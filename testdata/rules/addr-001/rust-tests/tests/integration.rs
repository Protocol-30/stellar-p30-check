use regex::Regex;

#[test]
fn fixture_regex() {
    let re = Regex::new(r"^[GMC][A-Z2-7]{55}$").unwrap();
    assert!(re.is_match("GABC"));
}
