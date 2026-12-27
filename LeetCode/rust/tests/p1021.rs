use leetcode::p1021::Solution;

#[test]
fn removes_outer_parentheses_from_multiple_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("(()())(())".to_string()),
        "()()()"
    );
}

#[test]
fn removes_outer_parentheses_from_nested_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("(()())(())(()(()))".to_string()),
        "()()()()(())"
    );
}

#[test]
fn returns_empty_string_for_primitive_groups() {
    assert_eq!(Solution::remove_outer_parentheses("()()".to_string()), "");
}

#[test]
fn returns_empty_string_for_single_primitive_group() {
    assert_eq!(Solution::remove_outer_parentheses("()".to_string()), "");
}

#[test]
fn removes_only_outermost_parentheses_from_deeply_nested_group() {
    assert_eq!(
        Solution::remove_outer_parentheses("((()))".to_string()),
        "(())"
    );
}

#[test]
fn removes_outer_parentheses_from_primitive_and_nested_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("()(())".to_string()),
        "()"
    );
}

#[test]
fn returns_empty_string_for_empty_input() {
    assert_eq!(Solution::remove_outer_parentheses("".to_string()), "");
}

#[test]
fn removes_outer_parentheses_from_two_nested_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("(())(())".to_string()),
        "()()"
    );
}

#[test]
fn removes_outer_parentheses_from_deeply_nested_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("(((())))".to_string()),
        "((()))"
    );
}

#[test]
fn removes_outer_parentheses_from_multiple_primitive_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("()()()()".to_string()),
        ""
    );
}

#[test]
fn removes_outer_parentheses_from_sequential_nested_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("((())())((()))".to_string()),
        "(())()(())"
    );
}

#[test]
fn removes_outer_parentheses_from_complex_nested_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("((()())(()))".to_string()),
        "(()())(())"
    );
}

#[test]
fn removes_outer_parentheses_from_alternating_groups() {
    assert_eq!(
        Solution::remove_outer_parentheses("()(())(()())()".to_string()),
        "()()()"
    );
}

#[test]
fn removes_outer_parentheses_from_large_group() {
    assert_eq!(
        Solution::remove_outer_parentheses("(((((())))))".to_string()),
        "((((()))))"
    );
}

#[test]
fn preserves_inner_parentheses_structure() {
    assert_eq!(
        Solution::remove_outer_parentheses("(()(()))".to_string()),
        "()(())"
    );
}
