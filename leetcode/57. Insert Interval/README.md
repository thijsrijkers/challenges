# Intuition
<!-- Describe your first thoughts on how to solve this problem. -->

# Approach
<!-- Describe your approach to solving the problem. -->

# Complexity
- Time complexity:
<!-- Add your time complexity here, e.g. $$O(n)$$ -->

- Space complexity:
<!-- Add your space complexity here, e.g. $$O(n)$$ -->

# Code
```c []
#define NONE INT_MIN

static void add(int** myNewIntervals, int* index, int* itemSet, int value) {
    if (*itemSet == 0) {
        myNewIntervals[*index] = malloc(2 * sizeof(int));
    }
    myNewIntervals[*index][*itemSet] = value;
    (*itemSet)++;

    if (*itemSet > 1) {
        (*index)++;
        *itemSet = 0;
    }
}

/**
 * Return an array of arrays of size *returnSize.
 * The sizes of the arrays are returned as *returnColumnSizes array.
 * Note: Both returned array and *columnSizes array must be malloced, assume caller calls free().
 */
int** insert(
     int** intervals, int intervalsSize, int* intervalsColSize, 
     int* newInterval, int newIntervalSize, int* returnSize, 
     int** returnColumnSizes
    ) {

    int flatSize = 2 * intervalsSize;
    int* valuesInterval = malloc((flatSize + 1) * sizeof(int));

    for(int i = 0; intervalsSize > i; i++) {
        valuesInterval[2 * i]     = intervals[i][0];
        valuesInterval[2 * i + 1] = intervals[i][1];
    }

    int** myNewIntervals = malloc((intervalsSize + 1) * sizeof(int*));
    int index = 0;
    int itemSet = 0;
    bool startDone = false;
    bool endDone = false;

    for(int i = 0; flatSize > i; i++) {  
        int value = valuesInterval[i];

        if (!startDone && value >= newInterval[0]) {
            if (i % 2 == 0) {
                add(myNewIntervals, &index, &itemSet, newInterval[0]);
            }
            startDone = true;
        }

        if (!endDone && value > newInterval[1]) {
            if (i % 2 == 0) {
                add(myNewIntervals, &index, &itemSet, newInterval[1]);
            }
            endDone = true;
        }

        if (value < newInterval[0] || value > newInterval[1]) {
            add(myNewIntervals, &index, &itemSet, value);
        }
    }

    if (!startDone) {
        add(myNewIntervals, &index, &itemSet, newInterval[0]);
    }
    if (!endDone) {
        add(myNewIntervals, &index, &itemSet, newInterval[1]);
    }

    *returnSize = index;
    *returnColumnSizes = malloc(index * sizeof(int));
    for (int k = 0; k < index; k++) {
        (*returnColumnSizes)[k] = 2;
    }

    return myNewIntervals;
}
```
