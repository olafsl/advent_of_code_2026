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

    // let time_start = Instant::now();
    // println!("Part 2: {}", part_b(&lines));
    // println!("Part 2 took: {:?}", time_start.elapsed());
}

type Row = Vec<Tile>;
type Grid = Vec<Row>;

fn get_directions(
    grid: &Grid,
    xy: Coordinate,
) -> (Option<bool>, Option<bool>, Option<bool>, Option<bool>) {
    let (x, y) = xy;
    let north = match grid[y - 1][x] {
        Tile::Obstruction | Tile::CornerNE | Tile::CornerNW | Tile::Horizontal => Some(false),
        Tile::CornerSE | Tile::CornerSW | Tile::Vertical => Some(true),
        _ => None,
    };
    let east = match grid[y][x + 1] {
        Tile::Obstruction | Tile::CornerSE | Tile::CornerNE | Tile::Vertical => Some(false),
        Tile::CornerSW | Tile::CornerNW | Tile::Horizontal => Some(true),
        _ => None,
    };
    let south = match grid[y + 1][x] {
        Tile::Obstruction | Tile::CornerSW | Tile::CornerSE | Tile::Horizontal => Some(false),
        Tile::CornerNE | Tile::CornerNW | Tile::Vertical => Some(true),
        _ => None,
    };
    let west = match grid[y][x - 1] {
        Tile::Obstruction | Tile::CornerSW | Tile::CornerNW | Tile::Vertical => Some(false),
        Tile::CornerSE | Tile::CornerNE | Tile::Horizontal => Some(true),
        _ => None,
    };
    return (north, east, south, west);
}

fn part_a(lines: Vec<String>) -> i64 {
    let mut grid: Grid = vec![];
    let mut queue: VecDeque<Coordinate> = VecDeque::new();
    fill_initial_grid(&mut grid, &mut queue, lines);

    // println!("{:?}", queue);
    // print_grid(&grid);

    loop {
        let Some((y, x)) = queue.pop_front() else {
            break;
        };
        // println!("Testing ({},{}): {}", x, y, grid[y][x]);
        if grid[y][x] != Tile::Damaged {
            continue;
        };

        let directions = get_directions(&grid, (x, y));

        // println!("Directions: {:?}", directions);
        let tile_found: Tile = match directions {
            (Some(false), _, Some(false), _) | (_, Some(true), _, Some(true)) => Tile::Horizontal,
            (_, Some(false), _, Some(false)) | (Some(true), _, Some(true), _) => Tile::Vertical,
            (Some(false), Some(false), _, _) | (_, _, Some(true), Some(true)) => Tile::CornerSW,
            (_, Some(false), Some(false), _) | (Some(true), _, _, Some(true)) => Tile::CornerNW,
            (_, _, Some(false), Some(false)) | (Some(true), Some(true), _, _) => Tile::CornerNE,
            (Some(false), _, _, Some(false)) | (_, Some(true), Some(true), _) => Tile::CornerSE,
            _ => Tile::Damaged,
        };

        println!("Tile ({},{}) found: {}", y, x, tile_found);
        if tile_found != Tile::Damaged {
            // println!(
            //     "Adding: {:?}, {:?}, {:?}, {:?}",
            //     (y - 1, x),
            //     (y, x + 1),
            //     (y + 1, x),
            //     (y, x - 1)
            // );
            grid[y][x] = tile_found.clone();

            queue.push_front((y - 1, x));
            queue.push_front((y, x + 1));
            queue.push_front((y + 1, x));
            queue.push_front((y, x - 1));
            print_grid(&grid);
        }
    }


    let sum: i64 = count_timecost(&grid);
    println!("Sum: {}", sum);
    return sum;
}


fn count_timecost(grid: &Grid) -> i64 {
    let mut sum: i64 = 0;
    for (y, row) in grid.iter().enumerate() {
        for (x, tile) in row.iter().enumerate() {
            let value: i64 = match tile {
                Tile::Vertical => 2,
                Tile::Horizontal => 3,
                Tile::CornerSE => 5,
                Tile::CornerSW => 7,
                Tile::CornerNE => 11,
                Tile::CornerNW => 13,
                _ => 0,
            };
            let addition =  value * (((y as i64))  + (((x as i64) - 1) * 1000));
            // println!("Tile ({},{}), {} has a value of {}", y, x, value, addition );
            sum += addition;
        }
    }

    return sum;
}

type Coordinate = (usize, usize);

fn fill_initial_grid(grid: &mut Grid, queue: &mut VecDeque<Coordinate>, lines: Vec<String>) {
    let mut first_row: Row = vec![];
    let mut final_row: Row = vec![];

    for (i, line) in lines.iter().enumerate() {
        first_row.push(Tile::Obstruction);
        final_row.push(Tile::Obstruction);

        for (j, char) in line.chars().enumerate() {
            let tile: Tile = char.into();
            if tile == Tile::Damaged {
                queue.push_back((i + 1, j + 1))
            }
        }

        let mut grid_row: Row = line.chars().map(|x: char| x.into()).collect();
        grid_row.insert(0, Tile::Obstruction);
        grid_row.push(Tile::Obstruction);

        grid.push(grid_row);
    }

    first_row.push(Tile::Obstruction);
    final_row.push(Tile::Obstruction);
    first_row.push(Tile::Obstruction);
    final_row.push(Tile::Obstruction);
    grid.insert(0, first_row);
    grid.push(final_row);
}

#[derive(PartialEq, Eq, Debug, Clone)]
enum Tile {
    Obstruction,
    Damaged,
    Vertical,
    Horizontal,
    CornerNE,
    CornerSE,
    CornerSW,
    CornerNW,
}

impl From<char> for Tile {
    fn from(item: char) -> Tile {
        match item {
            '#' => Tile::Obstruction,
            '.' => Tile::Damaged,
            '|' => Tile::Vertical,
            '-' => Tile::Horizontal,
            'F' => Tile::CornerSE,
            '7' => Tile::CornerSW,
            'L' => Tile::CornerNE,
            'J' => Tile::CornerNW,
            _ => panic!("Parsing error in {}", item),
        }
    }
}

impl fmt::Display for Tile {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let string = match self {
            Tile::Obstruction => "#",
            Tile::Damaged => ".",
            Tile::Vertical => "|",
            Tile::Horizontal => "-",
            Tile::CornerSE => "F",
            Tile::CornerSW => "7",
            Tile::CornerNE => "L",
            Tile::CornerNW => "J",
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
    fn test_part_1() {
        let input: String = "...#..\n......\nF...F.\nL..7..\n......\n...#..".to_string();
        let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();
        let expected = 12;
        let result = part_a(new_input);


        assert_eq!(result, expected);
    }

    // #[test]
    // fn test_counting() {
    //     let input: String = "F-7\n|#|\nL-J".to_string();
    //     let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();

    //     let mut grid: Grid = vec![];
    //     let mut queue: VecDeque<Coordinate> = VecDeque::new();
    //     fill_initial_grid(&mut grid, &mut queue, new_input);

    //     print_grid(&grid);
    //     let expected = 50104;
    //     let result = count_timecost(&grid);

    //     assert_eq!(result, expected);
    // }

    // #[test]
    // fn test_full() {
    //     let input: String = "F7F-.....7\n|||F..|L..\n..||FJL-..\n...LJF-..J\nL..7#L..-7\nF..JF-.F7|\n|F7#L..|||\n|||F...JLJ\n||||..---7\nLJLJL----J".to_string();
    //     let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();


    //     let expected = 1853455;
    //     let result = part_a(new_input);

        
    //     assert_eq!(result, expected);
    // }
}
