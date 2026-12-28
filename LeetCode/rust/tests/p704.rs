use leetcode::p704::Solution;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_target_in_middle() {
        let nums = vec![-1, 0, 3, 5, 9, 12];

        assert_eq!(Solution::search(nums, 9), 4);
    }

    #[test]
    fn test_target_at_beginning() {
        let nums = vec![-1, 0, 3, 5, 9, 12];

        assert_eq!(Solution::search(nums, -1), 0);
    }

    #[test]
    fn test_target_at_end() {
        let nums = vec![-1, 0, 3, 5, 9, 12];

        assert_eq!(Solution::search(nums, 12), 5);
    }

    #[test]
    fn test_target_not_found() {
        let nums = vec![-1, 0, 3, 5, 9, 12];

        assert_eq!(Solution::search(nums, 2), -1);
    }

    #[test]
    fn test_single_element_found() {
        let nums = vec![5];

        assert_eq!(Solution::search(nums, 5), 0);
    }

    #[test]
    fn test_single_element_not_found() {
        let nums = vec![5];

        assert_eq!(Solution::search(nums, 10), -1);
    }

    #[test]
    fn test_empty_array() {
        let nums: Vec<i32> = vec![];

        assert_eq!(Solution::search(nums, 5), -1);
    }

    #[test]
    fn test_negative_numbers() {
        let nums = vec![-10, -5, -2, 0, 3, 8];

        assert_eq!(Solution::search(nums, -5), 1);
    }

    #[test]
    fn test_two_elements() {
        let nums = vec![1, 3];

        assert_eq!(Solution::search(nums, 3), 1);
    }
}