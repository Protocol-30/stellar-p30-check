#![no_std]
use soroban_sdk::{contract, contractimpl, Env};

#[contract]
pub struct Vault;

#[contractimpl]
impl Vault {
    pub fn expired(env: Env, deadline: u64) -> bool {
        env.ledger().timestamp() >= deadline
    }

    pub fn record(env: Env, price: u64) {
        env.storage().persistent().set(&env.ledger().sequence(), &price);
    }
}
