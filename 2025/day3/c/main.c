#include <stdio.h>
#include <string.h>
#include <stdlib.h>

int getLargestIndex(char buf[], int length) {
    int max = 0;
    int maxIndex = 0;
    // NOTE: ignore the last one (can't be the largest in this case)
    for(int i = 0; i < length; ++i) {
        char current[1] = {buf[i]};
        int curr = atoi(current);
        if (curr > max) {
            maxIndex = i;
            max = curr;
        }
    }
    return maxIndex;
}

char* getSubString(char buf[], int start_index, int length) {
    char *result = (char*)malloc(sizeof(char) * length);
    for (int i = 0; i < length - 1; ++i) {
        result[i] = buf[start_index + i];
    }
    strcat(result, "\0");
    return result;
}

int main() {
    char path[64] = "test_input.txt";
    // char path[64] = "input.txt";
    FILE *file = fopen(path, "r");
    char buf[1024];
    int sum = 0;
    while (fgets(buf, 1024, file)) {
        // NOTE: Omit the \0 
        int length = strlen(buf) - 1;
        int max_index = getLargestIndex(buf, length - 1);
        int rest_length = length - (max_index + 1);
        char *rest_buf = getSubString(buf, max_index + 1, rest_length + 1);
        int second_max_index = getLargestIndex(rest_buf, rest_length);
        char resulting_number[3];
        sprintf(resulting_number, "%c%c", buf[max_index], rest_buf[second_max_index]);
        int value = atoi(resulting_number);
        sum += value;
    }
    printf("%d\n", sum);
    return 0;
}
