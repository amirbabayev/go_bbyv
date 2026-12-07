#!/bin/bash

hello() {
    echo "Hello, World!"
}
hello


sum=$[$1 + $2]
echo "The sum of $1 and $2 is: $sum"

num1=$3
num2=$4
function add {
    value=$[$1 + $2]
    echo "The sum of $1 and $2 is: $value"
}
add 65 45 
add $1 $2 
add $num1 $num2