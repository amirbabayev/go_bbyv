#!/bin/bash

cur_date=$(date)
scripname=$(basename "$0")
name=$1
num1=$2
num2=$3
op=$4

path=$5

mkdir path 

numofarg=$#

echo "My name is $name and the date is $cur_date"
echo "Num1 is $num1 and Num2 is $num2"
echo "The number of arguments passed is $numofarg"

sum=$((num1$op$num2)) 

echo "The Result of $num1 and $num2 is $sum"