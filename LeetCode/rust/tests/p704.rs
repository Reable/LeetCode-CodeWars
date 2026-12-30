use leetcode::p704::Solution;

#[test]
fn finds_target_in_middle_of_array() {
    let nums = vec![-1, 0, 3, 5, 9, 12];

    assert_eq!(Solution::search(nums, 9), 4);
}

#[test]
fn finds_target_at_beginning_of_array() {
    let nums = vec![-1, 0, 3, 5, 9, 12];

    assert_eq!(Solution::search(nums, -1), 0);
}

#[test]
fn finds_target_at_end_of_array() {
    let nums = vec![-1, 0, 3, 5, 9, 12];

    assert_eq!(Solution::search(nums, 12), 5);
}

#[test]
fn returns_negative_one_when_target_is_missing() {
    let nums = vec![-1, 0, 3, 5, 9, 12];

    assert_eq!(Solution::search(nums, 2), -1);
}

#[test]
fn finds_target_in_single_element_array() {
    let nums = vec![5];

    assert_eq!(Solution::search(nums, 5), 0);
}

#[test]
fn returns_negative_one_for_missing_single_element() {
    let nums = vec![5];

    assert_eq!(Solution::search(nums, 10), -1);
}

#[test]
fn returns_negative_one_for_empty_array() {
    let nums: Vec<i32> = vec![];

    assert_eq!(Solution::search(nums, 5), -1);
}

#[test]
fn finds_negative_target() {
    let nums = vec![-10, -5, -2, 0, 3, 8];

    assert_eq!(Solution::search(nums, -5), 1);
}

#[test]
fn finds_target_in_two_element_array() {
    let nums = vec![1, 3];

    assert_eq!(Solution::search(nums, 3), 1);
}
