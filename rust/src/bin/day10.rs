#![allow(dead_code, unused)]
use std::collections::VecDeque;
use std::fmt::{self, Debug};
use std::fs::File;
use std::io::{BufRead, BufReader};
use std::time::Instant;

fn main() {
    let file: File = File::open("./inputs/day9.txt").unwrap();
    let lines: Vec<String> = BufReader::new(file).lines().map(|x| x.unwrap()).collect();

    let time_start = Instant::now();
    println!("Part 1: {}", part_a(lines));
    println!("Part 1 took: {:?}", time_start.elapsed());
}

fn part_a(lines: Vec<String>) -> i64 {
    let mut mazes = vec![];
    let mut last_maze = vec![];
    for line in lines {
        if line != "" {
            last_maze.push(line);
        } else {
            mazes.push(last_maze);
            last_maze = vec![];
        }
    }

    let mut solution = 0;

    for maze in mazes {
        solution += solve_maze(maze);
    }

    return 0;
}

type Row = Vec<Tile>;
type Grid = Vec<Row>;

fn solve_maze(lines: Vec<String>) -> i64 {
    let mut grid: Grid = vec![];
    fill_initial_grid(&mut grid, lines);

    print_grid(&grid);

    return 0;
}

#[derive(Debug)]
struct Coordinate {
    x: usize,
    y: usize,
}

impl Coordinate {
    fn north(&self) -> Coordinate {
        Coordinate {
            x: self.x,
            y: self.y - 1,
        }
    }

    fn east(&self) -> Coordinate {
        Coordinate {
            x: self.x + 1,
            y: self.y,
        }
    }

    fn south(&self) -> Coordinate {
        Coordinate {
            x: self.x,
            y: self.y + 1,
        }
    }

    fn west(&self) -> Coordinate {
        Coordinate {
            x: self.x - 1,
            y: self.y,
        }
    }

    fn state(&self, grid: &Grid) -> Tile {
        grid[self.y][self.x]
    }
}

fn fill_initial_grid(grid: &mut Grid, lines: Vec<String>) {
    for line in lines.iter() {
        let grid_row: Row = line.chars().map(|x: char| x.into()).collect();
        grid.push(grid_row);
    }
}

fn is_dead_end(_grid: &Grid, _xy: Coordinate) -> bool {
    false
}

type Teleport = std::collections::LinkedList<Coordinate>;

fn fill_dead_ends(grid: &mut Grid) {
    let mut teleports: Vec<Teleport> = vec![];

    for (y, row) in grid.iter().enumerate() {
        for (x, _tile) in row.iter().enumerate() {
            let mut bordering_crystals = 0;

            for (i, j) in [(y - 1, x), (y, x + 1), (y + 1, x), (y, x - 1)] {
                if matches!(grid[i][j], Tile::Crystal) {
                    bordering_crystals += 1
                }
            }

            if bordering_crystals == 3 {
                queue.push_front(Coordinate { x, y })
            }
        }
    }
}

#[derive(PartialEq, Eq, Debug, Clone, Copy)]
enum Tile {
    Path,
    Crystal,
    Robot,
    Shelter,
}

impl From<char> for Tile {
    fn from(item: char) -> Tile {
        match item {
            '#' => Tile::Crystal,
            '.' => Tile::Path,
            '@' => Tile::Robot,
            'S' => Tile::Shelter,
            _ => panic!("Parsing error in {}", item),
        }
    }
}

impl fmt::Display for Tile {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let string = match self {
            Tile::Crystal => "#",
            Tile::Path => ".",
            Tile::Robot => "@",
            Tile::Shelter => "S",
        };
        write!(f, "{string}")
    }
}

fn print_grid(grid: &Grid) {
    grid.iter().for_each(|x| {
        x.iter().for_each(|tile| print!("{tile}"));
        print!("\n");
    });
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_maze1() {
        let input: String = "###################\n#@#...#@....#@....#\n#.#.#.#.###.#.#####\n#...#.#.#.#.#.#...#\n#.#####.#.#.#.#.#.#\n#....S#...#S#...#S#\n###################".to_string();
        let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();
        let expected = 26;
        let result = solve_maze(new_input);

        assert_eq!(result, expected);
    }

    #[test]
    fn test_maze2() {
        let input: String = "#########################\n#@..#.#@....#@..#.#@....#\n#.###.#.#####.#.#.#####.#\n#.....#.#...#.#.#.#.#...#\n#####.#.#.###.###.#.#.###\n#....S#....S#....S#....S#\n#########################".to_string();
        let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();
        let expected = 36;
        let result = solve_maze(new_input);

        assert_eq!(result, expected);
    }

    #[test]
    fn test_maze3() {
        let input: String = "#########################\n#@..#...#@....#.#@......#\n#.#.#.#.#.#####.#.#.#####\n#.#...#.#.#.....#.#.....#\n#.#######.#.###.#.#####.#\n#...#...#.#...#.#.#...#.#\n#.#.#.###.###.#.#.###.#.#\n#.#....S#.....#S#...#..S#\n#########################".to_string();
        let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();
        let expected = 48;
        let result = solve_maze(new_input);

        assert_eq!(result, expected);
    }
}
