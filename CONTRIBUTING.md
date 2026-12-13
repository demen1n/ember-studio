# Contributing

Thanks for helping. A few rules keep the project easy to work on.

## Before you start

- For anything larger than a small fix, open an issue first so we can agree
  on the approach.
- Read [AGENTS.md](AGENTS.md): it is the short rulebook for the code (in
  Russian), and it applies to people as much as to coding agents.

## Pull requests

- One topic per PR, small meaningful commits.
- `make check` must pass. Integration tests (`make test-int` or
  `make test-int-docker`) must pass on Firebird 5.0 when you touch database
  code.
- Never put passwords, connection strings, server names, paths to real
  databases or real data in code, tests, logs or commits.
- A new dependency needs a reason and a permissive license (MIT, BSD,
  Apache-2.0).

## Sign-off

Contributions are accepted under the project's [MIT license](LICENSE). Sign
each commit to certify the [Developer Certificate of
Origin](https://developercertificate.org):

```sh
git commit -s
```

This adds a `Signed-off-by:` line with your name and email.
