#include <stdio.h>

int main() {
    char strings[] = "HEllo";
    char strings2[] = {'w', 'o', 'r', 'l', 'd', '\0'};

    printf ("Both strings: %s %s.\n", strings, strings2);

    for (int i = 0; strings2[i] != '\0'; i++) {
        printf("%c", strings2[i]);
    }

    char name [50];
    printf("\nEnter your name: ");
    scanf("%s", name);
    printf("Your name is: %s.\n", name);

    while (getchar() != '\n'); // Clear the input buffer

    char full_name[50];
    printf("Enter your full name: ");
    fgets(full_name, sizeof(full_name), stdin);//where we store and how many bytes we need and standard input
    printf("Your name is: %s.\n", name);

    for (int i = 0; full_name[i] != '\0'; i++) {
    if (full_name[i] == '\n') {
        full_name[i] = '\0'; // Replace newline character with null terminator
    }
    }
    printf("\nYour full name is: %s.\n", full_name);
    
    return 0;
}

//scanf - stores only the first word, stops at whitespace
//fgets - stores a sentence with \n