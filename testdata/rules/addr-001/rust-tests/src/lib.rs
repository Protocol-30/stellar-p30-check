pub fn noop() {}

#[cfg(test)]
mod test {
    #[test]
    fn narrow() {
        let ok = |a: &str| a.starts_with('G') || a.starts_with('M') || a.starts_with('C');
        assert!(ok("GABC"));
    }
}
