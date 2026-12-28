use leetcode::p169::Solution;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_basic_case() {
        let nums = vec![3, 2, 3];

        assert_eq!(Solution::majority_element(nums), 3);
    }

    #[test]
    fn test_majority_at_end() {
        let nums = vec![2, 2, 1, 1, 1, 2, 2];

        assert_eq!(Solution::majority_element(nums), 2);
    }

    #[test]
    fn test_majority_at_beginning() {
        let nums = vec![1, 1, 1, 1, 2, 3, 4, 5];

        assert_eq!(Solution::majority_element(nums), 1);
    }

    #[test]
    fn test_single_element() {
        let nums = vec![42];

        assert_eq!(Solution::majority_element(nums), 42);
    }

    #[test]
    fn test_all_elements_equal() {
        let nums = vec![7, 7, 7, 7, 7];

        assert_eq!(Solution::majority_element(nums), 7);
    }

    #[test]
    fn test_negative_numbers() {
        let nums = vec![-1, -1, 2, -1, 3];

        assert_eq!(Solution::majority_element(nums), -1);
    }

    #[test]
    fn test_majority_with_many_different_elements() {
        let nums = vec![1, 2, 3, 1, 1, 4, 1, 1];

        assert_eq!(Solution::majority_element(nums), 1);
    }

    #[test]
    fn test_two_elements() {
        let nums = vec![5, 5];

        assert_eq!(Solution::majority_element(nums), 5);
    }
}