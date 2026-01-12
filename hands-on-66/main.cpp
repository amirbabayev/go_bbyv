 #include <iostream>
#include <string>
#include "arithmetic.h"
#include "geometry.h"

int main () {
    using std::cout;
    using std::string;

    bool a = true;
    cout << a << "\n";                        
    cout << std::boolalpha << a << "\n";      
    cout << "sizeof(bool): " << sizeof(a) 
         << " sizeof(int): " << sizeof(int) << "\n";

    int b = 12345678; 
    int counter = 1;
    while (b /= 10) {                       
        ++counter;
    }
    cout << "Number of digits: " << counter << '\n';

    b = 12345;
    string test_string = std::to_string(b);
    cout << "In number " << b << " -> " << test_string.size() << " digits\n";

    cout << "cube(2) = " << cube(2) << '\n';
    cout << "add(3, 7) = " << add(3, 7) << '\n';
    cout << "square_area(5) = " << square_area(5) << '\n';
    cout << "rectangle_area(4, 6) = " << rectangle_area(4, 6) << '\n';

    return 0;
}
