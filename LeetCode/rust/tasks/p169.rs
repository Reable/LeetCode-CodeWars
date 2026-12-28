use std::collections::HashMap;

pub struct Solution;

impl Solution {

    pub fn majority_element(nums: Vec<i32>) -> i32 {
        let mut candidate = nums[0];
        let mut count = 0;

        for num in nums {
            if num == candidate {
                count += 1;
                continue;
            }

            if count == 0{
                candidate = num;
                count = 1;
            } else {
                count -= 1;
            }
        }

        candidate
    }

    pub fn majority_element_v2(nums: Vec<i32>) -> i32 {
        let mut seen: HashMap<i32, i32> = HashMap::new();

        for num in nums {
            if seen.contains_key(&num) {
                *seen.get_mut(&num).unwrap() += 1;
            } else {
                seen.insert(num, 1);
            }
        }

        seen.into_iter()
            .max_by_key(|&(_,count)| count)
            .map(|(v, _)| v)
            .unwrap()
    }
}