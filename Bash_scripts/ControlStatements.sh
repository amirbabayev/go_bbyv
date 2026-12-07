#!/bin/bash

name1="amir"
name2="babayev"

if [ $name1 = $name2 ]
then 
    echo "The names are equal"
else 
    echo "The names are not equal"
fi


num1=10
num2=20

if [ $num1 -gt $num2 ]
then 
    echo "$num1 is greater than $num2"
elif [ $num1 -lt $num2 ]
then 
    echo "$num1 is less than $num2"
else 
    echo "$num1 is equal to $num2"
fi