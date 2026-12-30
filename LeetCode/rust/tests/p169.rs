
use leetcode::p169::Solution;

#[test]
fn finds_majority_element_in_basic_case() {
    let nums = vec![3, 2, 3];

    assert_eq!(Solution::majority_element(nums), 3);
}

#[test]
fn finds_majority_element_at_end_of_array() {
    let nums = vec![2, 2, 1, 1, 1, 2, 2];

    assert_eq!(Solution::majority_element(nums), 2);
}

#[test]
fn finds_majority_element_at_beginning_of_array() {
    let nums = vec![1, 1, 1, 1, 2, 3, 4, 5];

    assert_eq!(Solution::majority_element(nums), 1);
}

#[test]
fn finds_majority_element_in_single_element_array() {
    let nums = vec![42];

    assert_eq!(Solution::majority_element(nums), 42);
}

#[test]
fn handles_array_with_all_equal_elements() {
    let nums = vec![7, 7, 7, 7, 7];

    assert_eq!(Solution::majority_element(nums), 7);
}

#[test]
fn finds_majority_element_among_negative_numbers() {
    let nums = vec![-1, -1, 2, -1, 3];

    assert_eq!(Solution::majority_element(nums), -1);
}

#[test]
fn finds_majority_element_with_many_distinct_values() {
    let nums = vec![1, 2, 3, 1, 1, 4, 1, 1];

    assert_eq!(Solution::majority_element(nums), 1);
}

#[test]
fn finds_majority_element_in_two_element_array() {
    let nums = vec![5, 5];

    assert_eq!(Solution::majority_element(nums), 5);
}
