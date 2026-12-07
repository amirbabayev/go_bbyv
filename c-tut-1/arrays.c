#include <stdio.h>

int main() {
    int arr[5] = {1, 2, 3, 4, 5};
    for(int i = 0; i < 5; i++) {
        printf("The element at position %i is: %i.\n", i, arr[i]);
    }

    int total_size = sizeof(arr);
    printf("The total size of the array is: %i bytes.\n", total_size);

    int element_size = sizeof(arr[0]);
    printf("The size of each element in the array is: %i bytes.\n", element_size);

    int length = total_size / element_size;
    printf("The length of the array is: %i.\n", length);
    
    return 0;
}