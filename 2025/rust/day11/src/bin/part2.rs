use std::collections::HashMap;
use std::collections::HashSet;
use std::collections::VecDeque;
use std::io::stdin;
use std::io::stdout;

fn main() {
    let input = include_str!("input1.txt");

    let result = part2(input);

    dbg!(&result);
}

#[derive(Clone, Debug)]
struct Path<'a> {
    current_node: &'a str,
    visited: HashSet<&'a str>,
}

fn part2(input: &str) -> i32 {
    // We'll use a hashset from input to a set of outputs
    let connections: HashMap<String, HashSet<String>> = input
        .lines()
        .filter_map(|line| {
            let mut parts = line.split(':');
            let input = parts.next()?.to_string();
            let output = parts
                .next()?
                .split_whitespace()
                .map(String::from)
                .collect::<HashSet<String>>();

            Some((input, output))
        })
        .collect(); // Collect into a HashMap

    //Count svr -> dac
    let count1 = dbg!(count_paths(&connections, "svr", "dac"));
    //Count dac -> fft
    let count2 = dbg!(count_paths(&connections, "dac", "fft"));
    //Count fft -> out
    let count3 = dbg!(count_paths(&connections, "fft", "out"));

    //Count svr -> fft
    let count4 = dbg!(count_paths(&connections, "svr", "fft"));
    //Count fft -> dac
    let count5 = dbg!(count_paths(&connections, "fft", "dac"));
    //Count dac -> out
    let count6 = dbg!(count_paths(&connections, "dac", "out"));

    count1 * count2 * count3 + count4 * count5 * count6
}

fn count_paths(
    connections: &HashMap<String, HashSet<String>>,
    start: &'static str,
    end: &'static str,
) -> i32 {
    // Run bfs to find all paths from start to end
    let mut result = 0;
    let mut paths: VecDeque<Path> = VecDeque::new();

    paths.push_back(Path {
        visited: HashSet::from_iter(vec![start]),
        current_node: start,
    });

    while !paths.is_empty() {
        for path in &paths {
            dbg!(path);
        }
        dbg!("--");
        let path = paths.pop_front().unwrap();

        if path.current_node == end {
            result += 1;
        } else if let Some(outs) = connections.get(path.current_node) {
            for out in outs {
                if !path.visited.contains(&out.as_str()) {
                    let mut new_path = path.clone();
                    new_path.visited.insert(out);
                    new_path.current_node = out;
                    paths.push_back(new_path);
                }
            }
        }
        let mut s = String::new();
        let _ = stdin().read_line(&mut s);
    }
    result
}

#[cfg(test)]
mod tests {

    use super::*;

    #[test]
    fn part2_works() {
        let result = part2(
            "svr: aaa bbb
aaa: fft
fft: ccc
bbb: tty
tty: ccc
ccc: ddd eee
ddd: hub
hub: fff
eee: dac
dac: fff
fff: ggg hhh
ggg: out
hhh: out",
        );
        assert_eq!(result, 1)
    }
}
