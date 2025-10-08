#!/bin/bash

files=$(find . -type f -name "*.sh")
file_names=""

for file in $files
do
  base_name=$(basename "$file")
  name_without_extension=${base_name%.sh}
  file_names="$file_names
$name_without_extension"
done

sorted_names=$(echo "$file_names" | sort -r)

echo "$sorted_names" | sed '/^$/d'
