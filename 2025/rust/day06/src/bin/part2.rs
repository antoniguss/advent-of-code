fn main() {
    let input = include_str!("input1.txt");
    let result = part2(input);
    dbg!(result);
}

fn part2(input: &str) -> i64 {
    let lines: Vec<Vec<char>> = input.lines().map(|l| l.chars().collect()).collect();

    if lines.is_empty() {
        return 0;
    }

    // Determine max width to handle ragged lines
    let width = lines.iter().map(|l| l.len()).max().unwrap_or(0);

    let mut result = 0;
    let mut current_block: Vec<Vec<char>> = Vec::new();

    // Scan columns from left to right
    for x in 0..width {
        // Extract the vertical column at index x
        let col: Vec<char> = lines
            .iter()
            .map(|row| *row.get(x).unwrap_or(&' '))
            .collect();

        // If the column is entirely whitespace, it's a separator
        if col.iter().all(|c| c.is_whitespace()) {
            if !current_block.is_empty() {
                result += process_block(&current_block);
                current_block.clear();
            }
        } else {
            current_block.push(col);
        }
    }

    // Process the final block if it exists
    if !current_block.is_empty() {
        result += process_block(&current_block);
    }

    result
}

fn process_block(cols: &[Vec<char>]) -> i64 {
    // The operator is always at the bottom of the first column of the block
    let first_col = &cols[0];
    let op = first_col.last().unwrap_or(&' ');

    let mut values = Vec::new();

    // 1. The first number is found in the digits of the first column
    let first_num_str: String = first_col.iter().filter(|c| c.is_ascii_digit()).collect();

    if let Ok(n) = first_num_str.parse::<i64>() {
        values.push(n);
    }

    // 2. The remaining numbers are the full strings of the subsequent columns
    for col in &cols[1..] {
        let s: String = col.iter().collect();
        if let Ok(n) = s.trim().parse::<i64>() {
            values.push(n);
        }
    }

    match op {
        '+' => values.iter().sum(),
        '*' => values.iter().product(),
        _ => 0,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn part2_works() {
        let input = "123 328  51 64 
 45 64  387 23 
  6 98  215 314
*   +   *   +  ";
        assert_eq!(part2(input), 3263827);
    }
}

