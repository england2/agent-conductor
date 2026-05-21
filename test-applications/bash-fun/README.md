# bash-fun

A small Bash program that prints a randomized terminal celebration.

Run locally:

```sh
./bash-fun.sh --rounds 3
```

Run without delays for quick checks:

```sh
./bash-fun.sh --rounds 1 --no-delay
```

Build and run with Docker:

```sh
docker build -t bash-fun .
docker run --rm bash-fun
```
