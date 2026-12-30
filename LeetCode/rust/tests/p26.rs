use leetcode::p26::Solution;

#[test]
fn handles_empty_array() {
    let mut nums: Vec<i32> = vec![];
    let result = Solution::remove_duplicates(&mut nums);

    assert_eq!(result, 0);
}

#[test]
fn handles_array_without_duplicates() {
    let mut nums = vec![1, 2, 3, 4, 5];
    let result = Solution::remove_duplicates(&mut nums);

    assert_eq!(result, 5);
    assert_eq!(&nums[..result as usize], &[1, 2, 3, 4, 5]);
}

#[test]
fn handles_array_with_all_duplicates() {
    let mut nums = vec![7, 7, 7, 7, 7];
    let result = Solution::remove_duplicates(&mut nums);

    assert_eq!(result, 1);
    assert_eq!(&nums[..result as usize], &[7]);
}

#[test]
fn removes_mixed_duplicates() {
    let mut nums = vec![1, 1, 2, 2, 3, 3, 4];
    let result = Solution::remove_duplicates(&mut nums);

    assert_eq!(result, 4);
    assert_eq!(&nums[..result as usize], &[1, 2, 3, 4]);
}

#[test]
fn handles_negative_numbers_and_duplicates() {
    let mut nums = vec![-3, -3, -1, 0, 0, 2, 2];
    let result = Solution::remove_duplicates(&mut nums);

    assert_eq!(result, 4);
    assert_eq!(&nums[..result as usize], &[-3, -1, 0, 2]);
}

#[test]
fn handles_duplicates_that_are_not_adjacent() {
    let mut nums = vec![1, 2, 1, 3, 2, 4];
    let result = Solution::remove_duplicates(&mut nums);

    assert_eq!(result, 4);

    let mut actual = nums[..result as usize].to_vec();
    actual.sort();

    assert_eq!(actual, vec![1, 2, 3, 4]);
}

#[test]
fn handles_single_element_array() {
    let mut nums = vec![42];
    let result = Solution::remove_duplicates(&mut nums);

    assert_eq!(result, 1);
    assert_eq!(&nums[..result as usize], &[42]);
}