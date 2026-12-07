#include <stdio.h>

#define NUM_POINTS 5

int main() {
    int points[NUM_POINTS][3] = {
        {1, 4, 8},
        {4, 6, 9},
        {2, 6, 7},
        {3, 7, 9},
        {1, 4, 8}
    };

    for (int i = 0; i < NUM_POINTS; i++) {
        printf("Point %i is at coordinates: (%i, %i, %i).\n", i, points[i][0], points[i][1], points[i][2]);
    }

    return 0;
}