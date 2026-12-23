use regex::Regex;
use stellar_strkey::Strkey;

pub fn is_destination(s: &str) -> bool {
    let re = Regex::new(r"^[GMCW][A-Z2-7]{55,68}$").unwrap();
    re.is_match(s)
}

pub fn parse(s: &str) -> Option<&'static str> {
    match Strkey::from_string(s).ok()? {
        Strkey::PublicKeyEd25519(_) => Some("account"),
        Strkey::Contract(_) => Some("contract"),
        Strkey::MuxedContract(_) => Some("muxed contract"),
        _ => None,
    }
}

// The contract id that is invoked must not be W, so C-only is correct here.
pub fn invoked(id: &str) -> bool {
    id.starts_with('C')
}
