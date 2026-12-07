#!/bin/bash
while true 
do
    read -p "Enter a Linux Command or type 'exit': " cmd

    if [ $cmd = "exit" ]; 
    then
        echo "Exiting the script."
        break
    fi

    value=$($cmd)
    echo "The output of the command is: $value"
    done



counter=3
while [ $counter -le 4 ]
do
    echo "hello $counter"
    counter=$((counter+1))
done