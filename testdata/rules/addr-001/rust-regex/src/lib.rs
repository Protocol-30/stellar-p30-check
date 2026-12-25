use regex::Regex;

pub fn is_destination(s: &str) -> bool {
    // Accepts account, muxed-account and contract addresses, but not W.
    let re = Regex::new(r"^[GMC][A-Z2-7]{55,68}$").unwrap();
    re.is_match(s)
}
