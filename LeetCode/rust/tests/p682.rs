use leetcode::p682::Solution;

#[test]
fn calculates_score_for_basic_example() {
    let operations = vec!["5", "2", "C", "D", "+"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 30);
}

#[test]
fn calculates_score_for_complex_example() {
    let operations = vec![
        "5", "-2", "4", "C", "D", "9", "+", "+",
    ];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 27);
}

#[test]
fn returns_zero_when_last_record_is_cancelled() {
    let operations = vec!["1", "C"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 0);
}

#[test]
fn calculates_sum_of_positive_scores() {
    let operations = vec!["10", "20", "30"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 60);
}

#[test]
fn calculates_sum_of_negative_scores() {
    let operations = vec!["-5", "-10", "-15"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), -30);
}

#[test]
fn doubles_last_record() {
    let operations = vec!["5", "D"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 15);
}

#[test]
fn doubles_negative_record() {
    let operations = vec!["-5", "D"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), -15);
}

#[test]
fn adds_last_two_records() {
    let operations = vec!["5", "10", "+"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 30);
}

#[test]
fn adds_two_negative_records() {
    let operations = vec!["-5", "-10", "+"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), -30);
}

#[test]
fn cancels_last_record() {
    let operations = vec!["10", "20", "C"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 10);
}

#[test]
fn cancels_record_after_doubling() {
    let operations = vec!["5", "D", "C"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 5);
}

#[test]
fn handles_multiple_consecutive_doublings() {
    let operations = vec!["2", "D", "D"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 14);
}

#[test]
fn handles_multiple_consecutive_cancellations() {
    let operations = vec!["10", "20", "30", "C", "C"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 10);
}

#[test]
fn calculates_sum_after_doubling() {
    let operations = vec!["5", "10", "D", "+"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 65);
}

#[test]
fn handles_zero_score() {
    let operations = vec!["0", "D", "+"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 0);
}

#[test]
fn handles_mixed_positive_and_negative_scores() {
    let operations = vec!["10", "-5", "+", "D"];

    let operations = operations
        .into_iter()
        .map(String::from)
        .collect();

    assert_eq!(Solution::cal_points(operations), 20);
}
