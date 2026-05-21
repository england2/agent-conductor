use std::env;

fn main() {
    let args: Vec<String> = env::args().collect();

    if args.len() < 2 {
        eprintln!("Usage: {} <num> [num ...]", args[0]);
        std::process::exit(1);
    }

    let numbers = match parse_numbers(&args[1..]) {
        Ok(numbers) => numbers,
        Err(message) => {
            eprintln!("{message}");
            std::process::exit(1);
        }
    };

    let sum: i32 = numbers.iter().sum();
    let expression = numbers
        .iter()
        .map(|number| number.to_string())
        .collect::<Vec<String>>()
        .join(" + ");

    println!("The sum of {} is {}", expression, sum);
}

fn parse_numbers(args: &[String]) -> Result<Vec<i32>, String> {
    let mut numbers = Vec::with_capacity(args.len());

    for (index, arg) in args.iter().enumerate() {
        let number = arg
            .parse::<i32>()
            .map_err(|_| format!("arg {} must be a valid integer", index + 1))?;

        numbers.push(number);
    }

    Ok(numbers)
}

#[cfg(test)]
mod tests {
    use super::parse_numbers;

    #[test]
    fn accepts_any_number_of_integer_arguments() {
        let args = vec!["1".to_string(), "2".to_string(), "3".to_string()];

        assert_eq!(parse_numbers(&args), Ok(vec![1, 2, 3]));
    }

    #[test]
    fn rejects_invalid_integer_arguments() {
        let args = vec!["1".to_string(), "bad".to_string(), "3".to_string()];

        assert_eq!(
            parse_numbers(&args),
            Err("arg 2 must be a valid integer".to_string())
        );
    }
}
