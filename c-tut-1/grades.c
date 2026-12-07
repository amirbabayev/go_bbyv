#include <stdio.h>

int main() {
    int grades[2][4] = {
        {8, 9, 10, 7},
        {6, 8, 10, 10}
    };

    float average;

    for (int i = 0; i < 2; i++) {
        average = 0;

        for (int j = 0; j < 4; j++) {
            average += grades[i][j];
        }

        average = average / 4;
        printf("The average for course %i is %f.\n", i, average);
    }

    return 0;
}