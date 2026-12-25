/// Rough check used before parsing a payout address.
pub fn looks_like_payee(addr: &str) -> bool {
    addr.starts_with('G') || addr.starts_with('M') || addr.starts_with("C")
}

pub fn first_letter_ok(addr: &str) -> bool {
    matches!(addr.chars().next(), Some('G' | 'C'))
}
