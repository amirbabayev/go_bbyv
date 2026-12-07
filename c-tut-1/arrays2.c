#include <stdio.h>

#define LEN 4

int main() {
    int numbers[LEN];

    for (int i = 0; i < LEN; i++) {
        printf("Enter number: ");
        scanf("%i", &numbers[i]);
}
    printf("[");
    for (int i = 0; i < LEN; i++) {
        printf("%i", numbers[i]);
    }
    printf("]\n");
    for (int i = LEN - 1; i >= 0; i--) {
        printf("%i\n", numbers[i]);
    }

    printf("]");

    return 0;
}