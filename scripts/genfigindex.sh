#!/bin/bash

LASTDIR=""
TRAILER=""

find -type f -name "*.tex" -exec grep -Ha "%%$1" {} \; | (
  while read -r file title
  do
    file="$(echo $file|cut -f1 -d':')"
    dir="$(dirname "$file" | cut -f2- -d'/')"
    file="$(basename "$file")"

    if [[ "$LASTDIR" != "$dir" ]]; then
      echo $TRAILER
      echo "\subsection{$dir}"
      echo "\begin{description}"
      TRAILER="\end{description}"
      LASTDIR="$dir"
    fi

    echo "\item[$file] $title" #(**\marginnotelst{The description index entry}*)
  done

  echo "$TRAILER"
)

