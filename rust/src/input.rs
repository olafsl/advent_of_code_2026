use std::fs::{self, File};
use std::io::{self, BufRead, BufReader};
use std::num::ParseIntError;
use std::path::Path;

/// Reads `./input.txt` and returns its lines as a `Vec<String>`.
pub fn read_lines() -> io::Result<Vec<String>> {
    read_lines_from("./input.txt")
}

/// Reads a text file at `path` and returns its lines as a `Vec<String>`.
pub fn read_lines_from(path: impl AsRef<Path>) -> io::Result<Vec<String>> {
    let file = File::open(path)?;
    BufReader::new(file).lines().collect()
}

/// Reads `./input.txt` and returns its entire contents as a single `String`.
pub fn read_text() -> io::Result<String> {
    read_text_from("./input.txt")
}

/// Reads an entire text file at `path` and returns its contents as a single `String`.
pub fn read_text_from(path: impl AsRef<Path>) -> io::Result<String> {
    fs::read_to_string(path)
}

/// Parses a slice of strings into a `Vec<i64>`.
pub fn strings_to_ints(strings: &[String]) -> Result<Vec<i64>, ParseIntError> {
    strings.iter().map(|s| s.parse::<i64>()).collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::path::PathBuf;
    use std::time::{SystemTime, UNIX_EPOCH};

    fn unique_temp_path(name: &str) -> PathBuf {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        std::env::temp_dir().join(format!(
            "aoc_2026_{name}_{}_{nanos}.txt",
            std::process::id()
        ))
    }

    #[test]
    fn test_read_lines() {
        let path = unique_temp_path("read_lines");
        fs::write(&path, "first\nsecond\nthird\n").unwrap();

        let got = read_lines_from(&path).unwrap();
        let _ = fs::remove_file(&path);

        assert_eq!(got, vec!["first", "second", "third"]);
    }

    #[test]
    fn test_read_text() {
        let path = unique_temp_path("read_text");
        let want = "hello\nworld\n";
        fs::write(&path, want).unwrap();

        let got = read_text_from(&path).unwrap();
        let _ = fs::remove_file(&path);

        assert_eq!(got, want);
    }

    #[test]
    fn test_strings_to_ints() {
        let raw = vec!["1".to_string(), "-42".to_string(), "100".to_string()];
        assert_eq!(strings_to_ints(&raw).unwrap(), vec![1, -42, 100]);

        let invalid = vec!["1".to_string(), "abc".to_string()];
        assert!(strings_to_ints(&invalid).is_err());
    }
}
