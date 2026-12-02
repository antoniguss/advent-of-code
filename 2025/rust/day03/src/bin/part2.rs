fn main() {
    let input = include_str!("input2.txt");

    let result = part2(input);

    dbg!(&result);
}

fn part2(input: &str) -> u32 {
    input
        .lines()
        .map(|l| {
            let bank: Vec<u32> = l.chars().map(|c| c.to_digit(10).unwrap()).collect();
            find_joltage(&bank)
        })
        .sum()
}

fn find_joltage(bank: &[u32]) -> u32 {
    let mut result = 0;
    let mut last = 0;

    // First pick max from the first n - 12 elements, then

    for rem in (0..12).rev() {
        let (index, val) = bank[last..bank.len() - rem]
            .iter()
            .enumerate()
            .max_by(|(_, a), (_, b)| a.cmp(b))
            .map(|(index, val)| (index, val));
    }

    result
}

#[cfg(test)]
mod tests {

    use super::*;

    #[test]
    fn example_works() {
        let result = part2(
            "987654321111111
811111111111119
234234234234278
818181911112111",
        );
        assert_eq!(result, 357);
    }

    #[test]
    fn parts_work() {
        let bank: Vec<u32> = "987654321111111"
            .chars()
            .map(|c| c.to_digit(10).unwrap())
            .collect();
        assert_eq!(find_joltage(&bank), 98);

        let bank: Vec<u32> = "811111111111119"
            .chars()
            .map(|c| c.to_digit(10).unwrap())
            .collect();
        assert_eq!(find_joltage(&bank), 98);

        let bank: Vec<u32> = "234234234234278"
            .chars()
            .map(|c| c.to_digit(10).unwrap())
            .collect();
        assert_eq!(find_joltage(&bank), 98);

        let bank: Vec<u32> = "818181911112111"
            .chars()
            .map(|c| c.to_digit(10).unwrap())
            .collect();
        assert_eq!(find_joltage(&bank), 98);
    }
}
