fn main() {
    let input = include_str!("input1.txt");
    let result = part1(input);
    dbg!(result);
}

fn part1(input: &str) -> i64 {
    // Collect non-empty lines
    let mut lines: Vec<&str> = input.lines().filter(|l| !l.trim().is_empty()).collect();
    
    // The last line contains the operators
    let ops_line = lines.pop().expect("Input must have at least one line for operators");
    let ops: Vec<&str> = ops_line.split_whitespace().collect();

    // The remaining lines form the grid of numbers
    let grid: Vec<Vec<i64>> = lines.iter()
        .map(|line| {
            line.split_whitespace()
                .map(|token| token.parse().expect("Token should be a valid integer"))
                .collect()
        })
        .collect();

    let mut result = 0;

    // Iterate over each column defined by the operators
    for (col_idx, op) in ops.iter().enumerate() {
        // Collect all numbers in the current vertical column
        // filter_map safely handles cases where a row might be shorter (though unlikely in valid inputs)
        let col_values: Vec<i64> = grid.iter()
            .filter_map(|row| row.get(col_idx).copied())
            .collect();

        match *op {
            "+" => result += col_values.iter().sum::<i64>(),
            "*" => result += col_values.iter().product::<i64>(),
            _ => panic!("Unknown operator '{}' at column {}", op, col_idx),
        }
    }

    result
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn part1_works() {
        let input = "123 328  51 64
 45 64  387 23
  6 98  215 314
*   +   *   +";
        // 123*45*6 = 33210
        // 328+64+98 = 490
        // 51*387*215 = 4243575
        // 64+23+314 = 401
        // Sum = 4277556
        assert_eq!(part1(input), 4277556);
    }
}