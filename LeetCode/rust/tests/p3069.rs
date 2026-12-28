use leetcode::p3069::Solution;

#[test]
fn puts_number_into_first_when_its_last_is_greater() {
    assert_eq!(Solution::result_array(vec![2, 1, 3]), vec![2, 3, 1]);
}

#[test]
fn puts_number_into_second_otherwise() {
    assert_eq!(Solution::result_array(vec![1, 2, 3]), vec![1, 2, 3]);
}

#[test]
fn compares_last_elements() {
    let cases = [
        (vec![5, 4, 3, 8], vec![5, 3, 4, 8]),
        (vec![4, 3, 2, 5, 1], vec![4, 2, 3, 5, 1]),
    ];

    for (nums, expected) in cases {
        assert_eq!(Solution::result_array(nums), expected);
    }
}

#[test]
fn returns_short_input_unchanged() {
    for nums in [vec![], vec![7], vec![1, 2]] {
        assert_eq!(Solution::result_array(nums.clone()), nums);
    }
}
