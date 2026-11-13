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
typedef struct {
    int *values;
    int size;
    int capacity;
} RandomizedSet;


RandomizedSet* randomizedSetCreate() {
    RandomizedSet *s = malloc(sizeof(RandomizedSet));
    s->capacity = 200000;
    s->values = malloc(sizeof(int) * s->capacity);
    s->size = 0;
    return s;
}

bool randomizedSetInsert(RandomizedSet* obj, int val) {
    for (int i = 0; i < obj->size; i++) {
        if (obj->values[i] == val) {
            return false;
        }
    }

    obj->values[obj->size] = val;
    obj->size++;

    return true;
}

bool randomizedSetRemove(RandomizedSet* obj, int val) {
    int found = -1;

    for (int i = 0; i < obj->size; i++) {
        if (obj->values[i] == val) {
            found = i;
        }
    }

    if (found == -1) {
        return false;
    }

    obj->values[found] = obj->values[obj->size - 1];
    obj->size--;
    return true;
}

int randomizedSetGetRandom(RandomizedSet* obj) {
    int i = rand() % obj->size;
    return obj->values[i];
}

void randomizedSetFree(RandomizedSet* obj) {
    
}

/**
 * Your RandomizedSet struct will be instantiated and called as such:
 * RandomizedSet* obj = randomizedSetCreate();
 * bool param_1 = randomizedSetInsert(obj, val);
 
 * bool param_2 = randomizedSetRemove(obj, val);
 
 * int param_3 = randomizedSetGetRandom(obj);
 
 * randomizedSetFree(obj);
*/
```
