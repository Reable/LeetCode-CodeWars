use std::collections::HashSet;

pub struct Solution;

impl Solution {
    pub fn remove_duplicates(nums: &mut Vec<i32>) -> i32 {
        let mut temp: HashSet<i32> = HashSet::new();
        let mut count: usize = 0;

        for read in 0..nums.len() {
            let val = nums[read];
            if temp.insert(val) {
                nums[count] = val;
                count += 1;
            }
        }

        count as i32
    }
}