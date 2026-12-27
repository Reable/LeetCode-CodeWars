pub struct Solution;

impl Solution {
    pub fn remove_outer_parentheses(s: String) -> String {
        let mut lvl = 0;
        let mut result = String::new();

        for i in s.chars() {
            if i == '(' {
                if lvl > 0 {
                    result.push_str("(");
                }
                lvl += 1;
            } else {
                lvl -= 1;
                if lvl > 0 {
                    result.push_str(")");
                }
            }
        }

        result
    }
}
