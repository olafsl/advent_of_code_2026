#![allow(dead_code, unused)]
use std::cmp::Reverse;
use std::collections::{BinaryHeap, HashMap, VecDeque};
use std::fmt::{self, Debug};
use std::fs::File;
use std::io::{self, BufRead, BufReader, Write};
use std::time::{Duration, Instant};

fn main() {
    let file: File = File::open("./inputs/day10.txt").unwrap();
    let lines: Vec<String> = BufReader::new(file).lines().map(|x| x.unwrap()).collect();

    let time_start = Instant::now();
    println!("Part 1: {}", solve(&lines, Mode::Individual));
    println!("Part 1 took: {:?}", time_start.elapsed());

    let time_start = Instant::now();
    println!("Part 2: {}", solve(&lines, Mode::Broadcast));
    println!("Part 2 took: {:?}", time_start.elapsed());
}

#[derive(PartialEq, Eq, Debug, Clone, Copy)]
enum Mode {
    Individual,
    Broadcast,
}

fn solve(lines: &[String], mode: Mode) -> i64 {
    let mut mazes: Vec<Vec<String>> = vec![];
    let mut last_maze: Vec<String> = vec![];
    for line in lines {
        if line != "" {
            last_maze.push(line.clone());
        } else {
            mazes.push(last_maze);
            last_maze = vec![];
        }
    }
    if !last_maze.is_empty() {
        mazes.push(last_maze);
    }

    let mut solution = 1;
    let total_mazes = mazes.len();

    for (i, maze) in mazes.iter().enumerate() {
        let maze_result = solve_maze(maze, mode);
        solution *= maze_result;
    }

    return solution;
}

fn solve_maze(lines: &[String], mode: Mode) -> i64 {
    let (graph, robots) = build_graph(lines);

    match mode {
        Mode::Individual => {
            let mut total_steps = 0;
            for robot in robots {
                let steps = find_shortest_path(&graph, robot).unwrap();
                total_steps += steps;
            }
            return total_steps;
        }
        Mode::Broadcast => {
            let steps = find_shortest_broadcast_path(&graph, robots).unwrap();
            return steps;
        }
    }
}

fn compute_distances_to_shelter(graph: &Graph) -> Vec<i64> {
    let mut distances = vec![i64::MAX; graph.tiles.len()];
    let mut queue: VecDeque<TileId> = VecDeque::new();

    for tile in &graph.tiles {
        if tile.kind == TileKind::Shelter {
            distances[tile.id] = 0;
            queue.push_back(tile.id);
        }
    }

    while let Some(tile_id) = queue.pop_front() {
        let next_dist = distances[tile_id] + 1;
        for direction in Direction::ALL {
            if let Some(neighbor_id) = graph.neighbor(tile_id, direction) {
                if next_dist < distances[neighbor_id] {
                    distances[neighbor_id] = next_dist;
                    queue.push_back(neighbor_id);
                }
            }
        }
    }

    return distances;
}

fn find_shortest_broadcast_path(graph: &Graph, start_robots: Vec<Robot>) -> Option<i64> {
    let robot_count = start_robots.len();
    let distances = compute_distances_to_shelter(graph);

    let max_and_sum_dist = |robots: &[Robot]| -> (i64, i64) {
        let mut max_d = 0;
        let mut sum_d = 0;
        for robot in robots {
            let d = distances[robot.tile];
            if d > max_d {
                max_d = d;
            }
            sum_d += d;
        }
        (max_d, sum_d)
    };

    let mut queue: BinaryHeap<Reverse<(i64, i64, i64, Vec<Robot>)>> = BinaryHeap::new();
    let mut best_steps: HashMap<Vec<Robot>, i64> = HashMap::new();

    let (start_max, start_sum) = max_and_sum_dist(&start_robots);
    best_steps.insert(start_robots.clone(), 0);
    queue.push(Reverse((start_max, start_sum, 0, start_robots)));

    while let Some(Reverse((est_total, _sum_dist, steps, robots))) = queue.pop() {
        if best_steps.get(&robots).copied().unwrap_or(i64::MAX) < steps {
            continue;
        }

        let sheltered = robots.iter().filter(|r| r.is_at_shelter(graph)).count();

        if sheltered == robot_count {
            return Some(steps);
        }

        let next_steps = steps + 1;
        for direction in Direction::ALL {
            let next_robots = move_all_robots(graph, &robots, direction);
            if best_steps
                .get(&next_robots)
                .map_or(true, |&prev| next_steps < prev)
            {
                let (next_max, next_sum) = max_and_sum_dist(&next_robots);
                best_steps.insert(next_robots.clone(), next_steps);
                queue.push(Reverse((
                    next_steps + next_max,
                    next_sum,
                    next_steps,
                    next_robots,
                )));
            }
        }
    }

    return None;
}

fn find_shortest_path(graph: &Graph, start_robot: Robot) -> Option<i64> {
    let mut queue: VecDeque<(Robot, i64)> = VecDeque::new();
    let mut visited = vec![false; graph.tiles.len()];

    visited[start_robot.tile] = true;
    queue.push_back((start_robot, 0));

    while let Some((robot, steps)) = queue.pop_front() {
        if robot.is_at_shelter(graph) {
            return Some(steps);
        }

        for direction in Direction::ALL {
            let next_robot = robot.step(graph, direction);
            if !visited[next_robot.tile] {
                visited[next_robot.tile] = true;
                queue.push_back((next_robot, steps + 1));
            }
        }
    }

    return None;
}

type TileId = usize;

#[derive(PartialEq, Eq, Debug, Clone, Copy, Hash)]
enum Direction {
    North,
    East,
    South,
    West,
}

impl Direction {
    const ALL: [Direction; 4] = [
        Direction::North,
        Direction::East,
        Direction::South,
        Direction::West,
    ];
}

#[derive(PartialEq, Eq, Debug, Clone, Copy)]
enum TileKind {
    Path,
    Shelter,
}

#[derive(Debug, Clone)]
struct Tile {
    id: TileId,
    kind: TileKind,
    north: Option<TileId>,
    east: Option<TileId>,
    south: Option<TileId>,
    west: Option<TileId>,
}

impl Tile {
    fn neighbor(&self, direction: Direction) -> Option<TileId> {
        match direction {
            Direction::North => self.north,
            Direction::East => self.east,
            Direction::South => self.south,
            Direction::West => self.west,
        }
    }
}

#[derive(Debug, Clone)]
struct Graph {
    tiles: Vec<Tile>,
}

impl Graph {
    fn tile(&self, id: TileId) -> &Tile {
        &self.tiles[id]
    }

    fn neighbor(&self, id: TileId, direction: Direction) -> Option<TileId> {
        self.tiles[id].neighbor(direction)
    }
}

#[derive(PartialEq, Eq, PartialOrd, Ord, Debug, Clone, Copy, Hash)]
struct Robot {
    tile: TileId,
}

impl Robot {
    fn step(&self, graph: &Graph, direction: Direction) -> Robot {
        let next_tile = graph.neighbor(self.tile, direction).unwrap_or(self.tile);
        Robot { tile: next_tile }
    }

    fn move_dir(&mut self, graph: &Graph, direction: Direction) -> bool {
        if let Some(next_tile) = graph.neighbor(self.tile, direction) {
            self.tile = next_tile;
            return true;
        }
        return false;
    }

    fn move_north(&mut self, graph: &Graph) -> bool {
        self.move_dir(graph, Direction::North)
    }

    fn move_east(&mut self, graph: &Graph) -> bool {
        self.move_dir(graph, Direction::East)
    }

    fn move_south(&mut self, graph: &Graph) -> bool {
        self.move_dir(graph, Direction::South)
    }

    fn move_west(&mut self, graph: &Graph) -> bool {
        self.move_dir(graph, Direction::West)
    }

    fn is_at_shelter(&self, graph: &Graph) -> bool {
        graph.tile(self.tile).kind == TileKind::Shelter
    }
}

fn move_all_robots(graph: &Graph, robots: &[Robot], direction: Direction) -> Vec<Robot> {
    robots
        .iter()
        .map(|robot| robot.step(graph, direction))
        .collect()
}

fn build_graph(lines: &[String]) -> (Graph, Vec<Robot>) {
    let mut tiles: Vec<Tile> = vec![];
    let mut robots: Vec<Robot> = vec![];
    let mut tile_ids: Vec<Vec<Option<TileId>>> = vec![];

    for line in lines {
        let mut row: Vec<Option<TileId>> = vec![];
        for ch in line.chars() {
            match ch {
                '#' => row.push(None),
                '.' | '@' | 'S' => {
                    let id = tiles.len();
                    let kind = if ch == 'S' {
                        TileKind::Shelter
                    } else {
                        TileKind::Path
                    };
                    tiles.push(Tile {
                        id,
                        kind,
                        north: None,
                        east: None,
                        south: None,
                        west: None,
                    });
                    if ch == '@' {
                        robots.push(Robot { tile: id });
                    }
                    row.push(Some(id));
                }
                _ => panic!("Parsing error in {}", ch),
            }
        }
        tile_ids.push(row);
    }

    let height = tile_ids.len();
    for y in 0..height {
        let width = tile_ids[y].len();
        for x in 0..width {
            let Some(id) = tile_ids[y][x] else {
                continue;
            };

            if y > 0 {
                tiles[id].north = tile_ids[y - 1].get(x).copied().flatten();
            }
            if x + 1 < width {
                tiles[id].east = tile_ids[y][x + 1];
            }
            if y + 1 < height {
                tiles[id].south = tile_ids[y + 1].get(x).copied().flatten();
            }
            if x > 0 {
                tiles[id].west = tile_ids[y][x - 1];
            }
        }
    }

    return (Graph { tiles }, robots);
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_maze1() {
        let input: String = "###################\n#@#...#@....#@....#\n#.#.#.#.###.#.#####\n#...#.#.#.#.#.#...#\n#.#####.#.#.#.#.#.#\n#....S#...#S#...#S#\n###################".to_string();
        let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();
        let expected_a = 28;
        let result_a = solve_maze(&new_input, Mode::Individual);
        assert_eq!(result_a, expected_a);
        
        let expected_b = 21;
        let result_b = solve_maze(&new_input, Mode::Broadcast);
        assert_eq!(result_b, expected_b);
    }

    #[test]
    fn test_maze2() {
        let input: String = "#########################\n#@..#.#@....#@..#.#@....#\n#.###.#.#####.#.#.#####.#\n#.....#.#...#.#.#.#.#...#\n#####.#.#.###.###.#.#.###\n#....S#....S#....S#....S#\n#########################".to_string();
        let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();
        let expected_a = 36;
        let result_a = solve_maze(&new_input, Mode::Individual);

        assert_eq!(result_a, expected_a);

        let expected_b = 16;
        let result_b = solve_maze(&new_input, Mode::Broadcast);
        assert_eq!(result_b, expected_b);
    }

    #[test]
    fn test_maze3() {
        let input: String = "#########################\n#@..#...#@....#.#@......#\n#.#.#.#.#.#####.#.#.#####\n#.#...#.#.#.....#.#.....#\n#.#######.#.###.#.#####.#\n#...#...#.#...#.#.#...#.#\n#.#.#.###.###.#.#.###.#.#\n#.#....S#.....#S#...#..S#\n#########################".to_string();
        let new_input: Vec<String> = input.split("\n").map(|x| x.to_string()).collect();
        let expected_a = 48;
        let result_a = solve_maze(&new_input, Mode::Individual);

        assert_eq!(result_a, expected_a);

        let expected_b = 34;
        let result_b = solve_maze(&new_input, Mode::Broadcast);
        assert_eq!(result_b, expected_b);
    }
}
