# logtop

Find the most frequent words in a text file.

    > logtop -n 5 main.go

    COUNT  WORD
    3      "Logtop:
    2      w,
    1      "How
    1      "text/tabwriter"
    1      words[j].word

## Flags

- `-n N` — how many words to show (default 10)

## Build

    go build -o logtop.exe .

## How it counts

The file is read line by line, split on whitespace, and each word is counted in a map.
Results are sorted by count (highest first), with ties sorted alphabetically.

## Limits

- Works on text: logs, `.txt`, `.csv`, source code. Binary files (`.docx`, `.pdf`, `.exe`) produce meaningless output.
- A "word" is anything separated by whitespace — punctuation is counted as part of the word.
- No case folding: `Error` and `error` are counted separately.
- A single line longer than 64 KB stops the scan with an error.