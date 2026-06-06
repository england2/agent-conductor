use std::env;

fn main() {
    let args: Vec<String> = env::args().collect();

    if args.len() < 2 {
        eprintln!("Usage: {} <num> [num ...]", args[0]);
        std::process::exit(1);
    }

    let sum = sum_arguments(&args[1..]).unwrap_or_else(|error| {
        eprintln!("{error}");
        std::process::exit(1);
    });

    println!("The sum is {}", sum);
}

fn sum_arguments(args: &[String]) -> Result<i32, String> {
    let mut sum = 0;

    for (index, arg) in args.iter().enumerate() {
        let value: i32 = arg
            .parse()
            .map_err(|_| format!("arg {} must be a valid integer", index + 1))?;

        sum += value;
    }

    Ok(sum)
}

#[cfg(test)]
mod tests {
    use super::sum_arguments;

    #[test]
    fn sums_one_argument() {
        let args = vec![String::from("7")];

        assert_eq!(sum_arguments(&args), Ok(7));
    }

    #[test]
    fn sums_multiple_arguments() {
        let args = vec![
            String::from("1"),
            String::from("2"),
            String::from("3"),
            String::from("4"),
        ];

        assert_eq!(sum_arguments(&args), Ok(10));
    }

    #[test]
    fn rejects_invalid_arguments() {
        let args = vec![String::from("1"), String::from("nope")];

        assert_eq!(
            sum_arguments(&args),
            Err(String::from("arg 2 must be a valid integer"))
        );
    }
}
