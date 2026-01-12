#include <vector>
#include <iostream>
#include "function.h"

int main()
{
    std::vector<int> vec = {1, 2, 3, 4, 5};

    print_vector(vec);
    double_vector_values(vec);
    print_vector(vec);

    std::cout << "Recursive factorial (5): " << fact_rec(5) << '\n';
    std::cout << "Iterative factorial (10): " << fact_iter(10) << '\n';

    return 0;
}
