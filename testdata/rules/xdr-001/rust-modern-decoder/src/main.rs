use stellar_xdr::curr::{LedgerHeader, Limits, ReadXdr, StellarValueExt};

fn main() {
    let b64 = std::env::args().nth(1).unwrap();
    let header = LedgerHeader::from_xdr_base64(b64, Limits::none()).unwrap();
    match header.scp_value.ext {
        StellarValueExt::Signed(_) | StellarValueExt::SignedMs(_) => println!("signed"),
        _ => println!("other"),
    }
}
