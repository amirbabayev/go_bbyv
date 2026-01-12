#include <iostream>
#include <vector>
#include "function.h"

void print_vector(const std::vector<int>& v)
{
    for (auto const& elem : v)
        std::cout << elem << ' ';
    std::cout << std::endl;
}

void double_vector_values(std::vector<int>& v)
{
    for (auto& elem : v)
        elem *= 2;
}

int fact_rec(int n)
{
    if (n <= 1) return 1;
    return n * fact_rec(n - 1);
}

double fact_iter(double n)
{
    double result = 1;
    for (int i = 1; i <= n; i++)
        result *= i;
    return result;
}

