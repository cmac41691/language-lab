#include <stdio.h>
#include <stdlib.h>
#include <time.h>

int main() {

    srand(time(NULL));

    for(int i = 0; i < 5; i++) {
        int random_roll = rand() % 6 + 1;
        printf("you rolled a %d\n", random_roll);
    }

    return 0;
}