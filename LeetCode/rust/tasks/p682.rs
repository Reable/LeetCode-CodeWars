pub struct Solution;

impl Solution {
    pub fn cal_points(operations: Vec<String>) -> i32 {
        let mut result: Vec<i32> = vec![];

        for operation in operations {
            match operation.as_bytes()[0] {
                b'C' => {
                    result.pop().unwrap_or(0);
                },
                b'D' => {
                    result.push(*result.last().unwrap_or(&0) * 2);
                },
                b'+' => {
                    if result.len() >= 2 {
                        let l = result.len();
                        let a = result[l - 1];
                        let b = result[l - 2];
                        result.push(a+b);
                    }
                },
                _ => {
                    result.push(operation.parse::<i32>().unwrap())
                }
            }
        }

        result.iter().sum()
    }
}