use std::fs::File;
use std::io::{BufRead, BufReader};
use std::ops::Range;
use std::time::Instant;

fn main() {
    let file: File = File::open("./inputs/day8.txt").unwrap();
    let lines: Vec<String> = BufReader::new(file).lines().map(|x| x.unwrap()).collect();

    let time_start = Instant::now();
    println!("Part 1: {}", part_a(&lines));
    println!("Part 1 took: {:?}", time_start.elapsed());

    let time_start = Instant::now();
    println!("Part 2: {}", part_b(&lines));
    println!("Part 2 took: {:?}", time_start.elapsed());
}

fn part_a(input: &[String]) -> String {
    let mut passphrase = input[0].replacen("Seed: ", "", 1);
    let start: usize = input[1]
        .replacen("Password start: ", "", 1)
        .parse()
        .unwrap();
    let length: usize = input[2]
        .replacen("Password length: ", "", 1)
        .parse()
        .unwrap();

    let mut i = 1;
    while passphrase.len() < start + length {
        let reversed: String = passphrase[i - 1..i * 2 - 1].chars().rev().collect();
        passphrase.push_str(&reversed);
        i += 1;
    }

    println!("Final passphrase: {passphrase}");
    let segment = &passphrase[start - 1..start + length - 1];
    println!("Returning passphrase segment: {segment}");
    segment.to_string()
}

fn part_b(input: &[String]) -> String {
    let passphrase = input[0].replacen("Seed: ", "", 1);
    println!("Passphrase: {passphrase}");
    let mut start: u64 = input[1]
        .replacen("Password start: ", "", 1)
        .parse()
        .unwrap();
    let length: u64 = input[2]
        .replacen("Password length: ", "", 1)
        .parse()
        .unwrap();

    start += 100_000_000_000_000;

    let target_start = start;
    let target_end = start + length - 1;

    let mut iterations: Vec<Range<usize>> = Vec::new();

    let mut i = 1;
    while i == 1 || iterations.last().unwrap().end < target_end.try_into().unwrap() {
        iterations.push(i - 1..i * 2 - 1);
        i += 1;
    }

    let mut string_needed = String::new();
    string_needed.push_str(&passphrase);
    // println!("String needed so far: {string_needed}");
    for range in &iterations {
        // println!("Processing range: {range:?}");
        let start = range.start;
        let end = range.end;
        let segment = &string_needed[start.try_into().unwrap()..end.try_into().unwrap()];
        let reversed_segment = segment.chars().rev().collect::<String>();
        // println!("Segment: {reversed_segment}");
        string_needed.push_str(&reversed_segment);
        // println!("String needed after appending segment: {string_needed}");
    }
    // println!("String needed: {string_needed}");

    let passphrase_segment =
        &string_needed[(target_start - 1).try_into().unwrap()..target_end.try_into().unwrap()];
    println!("Iteration length: {iterations:?}");
    println!("Passphrase segment: {passphrase_segment}");
    return passphrase_segment.to_string();
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_part_1() {
        let input = vec![
            "Seed: abcde".to_string(),
            "Password start: 60".to_string(),
            "Password length: 8".to_string(),
        ];
        let expected = "dceacbed";
        let result = part_a(&input);
        assert_eq!(result, expected);
    }

    #[test]
    fn test_part_2() {
        let input = vec![
            "Seed: abcde".to_string(),
            "Password start: 60".to_string(),
            "Password length: 8".to_string(),
        ];
        let expected = "edebcaac";
        let result = part_b(&input);
        assert_eq!(result, expected);
    }
}
