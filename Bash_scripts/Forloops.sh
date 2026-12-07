#!/bin/bash

for var in hello 56 3 maheshya 78
do
    echo "The value of the variable is: $var"
done

for var in {56..6}
do 
    echo "The value of the variable is: $var"
done 

for ((i=1; i<50; i+=10))
do 
    echo "The value of the variable is: $i"
done 

for i in ~/Desktop/BashScripts/*.sh
do
    echo "The value of the variable is: $i"
done 