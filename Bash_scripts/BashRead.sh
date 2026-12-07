#!/bin/bash

echo "Please enter a message: "
read message 

echo "The message is $message"

read -p "Enter number 01: " name1
read -p "Enter number 02: " name2

read -p "Enter the operation you want to perform (+, -, *, /): " op

sum=$((name1$op$name2))
echo "The result is: $sum"

read -p "Enter your parameters (num num1 num2): " name  num1 num2
echo "The name is $name num1 is: $num1 and num2 is: $num2"