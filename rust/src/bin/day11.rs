#![allow(dead_code, unused)]
use regex::{Captures, Match, Regex, RegexSet};
use std::cmp::Ordering;
use std::cmp::Reverse;
use std::collections::{BinaryHeap, HashMap, VecDeque};
use std::fmt::{self, Debug};
use std::fs::File;
use std::io::{self, BufRead, BufReader, Write};
use std::time::{Duration, Instant};

fn main() {
    let file: File = File::open("./inputs/day11.txt").unwrap();
    let lines: Vec<String> = BufReader::new(file).lines().map(|x| x.unwrap()).collect();

    const INPUT: usize = 2026;

    let time_start = Instant::now();
    println!("Part 1: {}", solve(lines.clone()));
    println!("Part 1 took: {:?}", time_start.elapsed());

    let time_start = Instant::now();
    println!("Part 2: {}", solve_b(lines));
    println!("Part 2 took: {:?}", time_start.elapsed());
}

fn solve(lines: Vec<String>) -> isize {
    lines
        .iter()
        .map(|line| parse_command(line))
        .fold(2026, |acc, f| f(acc))
}

fn solve_b(lines: Vec<String>) -> usize {
    let mut solutions = vec![];
    for i in i8::MIN..i8::MAX {
        let item = lines
            .iter()
            .map(|line| parse_command(line))
            .fold(i.into(), |acc, f| f(acc));
        if item == 2026 {
            solutions.push(i);
        }
    }
    return solutions.len();
}



fn create_add_command(captures: Captures) -> impl Fn(isize) -> isize {
    let bla: isize = captures["number"].parse().unwrap();
    move |acc: isize| acc + bla
}

fn create_sub_command(captures: Captures) -> impl Fn(isize) -> isize {
    let number: isize = captures["number"].parse().unwrap();
    move |acc: isize| number - acc
}

fn create_add_gt_command(captures: Captures) -> impl Fn(isize) -> isize {
    let number: isize = captures["number"].parse().unwrap();
    let condition: isize = captures["condition"].parse().unwrap();

    move |acc: isize| {
        if acc > condition { acc + number } else { acc }
    }
}

fn create_add_lt_command(captures: Captures) -> impl Fn(isize) -> isize {
    let number: isize = captures["number"].parse().unwrap();
    let condition: isize = captures["condition"].parse().unwrap();

    move |acc: isize| {
        if acc < condition { acc + number } else { acc }
    }
}

fn create_sub_gt_command(captures: Captures) -> impl Fn(isize) -> isize {
    let number: isize = captures["number"].parse().unwrap();
    let condition: isize = captures["condition"].parse().unwrap();

    move |acc: isize| {
        if acc > condition { number - acc } else { acc }
    }
}

fn create_sub_lt_command(captures: Captures) -> impl Fn(isize) -> isize {
    let number: isize = captures["number"].parse().unwrap();
    let condition = captures["condition"].parse().unwrap();

    move |acc: isize| {
        if acc < condition { number - acc } else { acc }
    }
}

type Command<'a> = Box<dyn Fn(isize) -> isize + 'a>;

fn parse_command<'a>(line: &'a str) -> Command<'a> {
    let add_re = Regex::new(r"^acc = acc \+ (?<number>-?\d+)$").unwrap();
    let sub_re = Regex::new(r"^acc = (?<number>-?\d+) - acc$").unwrap();
    let add_gt_re =
        Regex::new(r"^acc = acc \+ (?<number>-?\d+) if acc > (?<condition>-?\d+)$").unwrap();
    let add_lt_re =
        Regex::new(r"^acc = acc \+ (?<number>-?\d+) if acc < (?<condition>-?\d+)$").unwrap();
    let sub_gt_re =
        Regex::new(r"^acc = (?<number>-?\d+) - acc if acc > (?<condition>-?\d+)$").unwrap();
    let sub_lt_re =
        Regex::new(r"^acc = (?<number>-?\d+) - acc if acc < (?<condition>-?\d+)$").unwrap();

    if let Some(captures) = add_re.captures(line) {
        return Box::new(create_add_command(captures));
    }

    if let Some(captures) = sub_re.captures(line) {
        return Box::new(create_sub_command(captures));
    }

    if let Some(captures) = add_gt_re.captures(line) {
        return Box::new(create_add_gt_command(captures));
    }

    if let Some(captures) = add_lt_re.captures(line) {
        return Box::new(create_add_lt_command(captures));
    }

    if let Some(captures) = sub_gt_re.captures(line) {
        return Box::new(create_sub_gt_command(captures));
    }

    if let Some(captures) = sub_lt_re.captures(line) {
        return Box::new(create_sub_lt_command(captures));
    }

    panic!("No parse found: {}", line)
}
