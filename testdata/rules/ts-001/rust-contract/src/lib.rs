#![no_std]
use soroban_sdk::{contract, contractimpl, contracttype, Env};

#[contracttype]
pub enum DataKey {
    Last,
    Price(u64),
}

#[contract]
pub struct Oracle;

#[contractimpl]
impl Oracle {
    pub fn rate(env: Env, moved: u64) -> u64 {
        let last: u64 = env.storage().instance().get(&DataKey::Last).unwrap_or(0);
        moved / (env.ledger().timestamp() - last)
    }

    pub fn record(env: Env, price: u64) {
        env.storage().persistent().set(&env.ledger().timestamp(), &price);
    }

    pub fn check(env: Env, last_timestamp: u64) {
        assert!(env.ledger().timestamp() > last_timestamp);
    }
}
