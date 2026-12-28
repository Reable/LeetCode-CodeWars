pub struct Solution;

impl Solution {
    pub fn result_array(nums: Vec<i32>) -> Vec<i32> {
        if nums.len() <= 2 {
            return nums;
        }

        let mut arr1 = Vec::with_capacity(nums.len());
        arr1.push(nums[0]);

        let mut arr2 = vec![nums[1]];

        for &num in &nums[2..] {
            if arr1[arr1.len() - 1] > arr2[arr2.len() - 1] {
                arr1.push(num)
            } else {
                arr2.push(num)
            }
        }
        arr1.extend(arr2);
        arr1
    }
}
