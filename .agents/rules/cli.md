# Command-line tools

Shared, and managed by frip: don't edit this file here.

- A command parses its input, calls a service, and prints the result. The rules
  are in the service, which knows nothing about the command line
- Results go to standard output. Messages, warnings and questions go to standard
  error, so that the output can be piped
- Never wait for an answer without a terminal: fail, and name the flag that gives
  it
- Ask before a change that cannot be undone, and offer a flag that says yes
- An error says what is wrong and what to do about it. The exit status is not 0
- `--help` is part of the feature: say what the command changes and what it leaves
  alone
