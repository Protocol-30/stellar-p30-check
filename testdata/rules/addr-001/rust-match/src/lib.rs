use stellar_xdr::curr::ScAddress;

pub fn kind(a: &ScAddress) -> &'static str {
    match a {
        ScAddress::Account(_) => "account",
        ScAddress::Contract(_) => "contract",
        _ => "other",
    }
}

pub fn strict(a: &ScAddress) -> u8 {
    match a {
        ScAddress::Account(_) => 0,
        ScAddress::Contract(_) => 1,
        ScAddress::MuxedAccount(_) => 2,
        ScAddress::ClaimableBalance(_) => 3,
        ScAddress::LiquidityPool(_) => 4,
    }
}
