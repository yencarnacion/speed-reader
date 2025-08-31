#!/usr/bin/env bash
#
# Usage:
#   ./speedreader.sh /path/to/textfile.txt
#
# Optional: you can pass a port with --port <number>

# Exit if no file argument is provided
if [ -z "$1" ]; then
  echo "Usage: $0 <path-to-text-file> [--port N]"
  exit 1
fi

# First argument is the file path
FILE="$1"
shift # shift so that any extra args (like --port) are passed through

# Run the Go program in the current directory with the provided file
go run . --file "$FILE" "$@"
