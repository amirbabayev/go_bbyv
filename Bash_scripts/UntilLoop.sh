#!/bin/bash
count=1

until [ $count -gt 5 ]
do
    echo "Hello $count"
    count=$((count+1))
done