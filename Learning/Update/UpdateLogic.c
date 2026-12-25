//
// Created by Fenix Hongell on 22.12.2026.
//

#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdbool.h>
#include <stdlib.h>
#include <string.h>

enum {
    SLOT1 = 0,
    SLOT2 = 1,
    SLOT1_TRIAL = 2,
    SLOT2_TRIAL = 3,
    SLOT1_TRIAL_ACTIVATED = 4,
    SLOT2_TRIAL_ACTIVATED = 5,
    STATE_COUNT
};

enum {
    SLOT_FLAG_INDEX = 0,
    HEADER_SIZE = 1,
    SUM_SIZE = 1,
    SLOT_SIZE = 4,
    SLOT1_OFFSET = HEADER_SIZE,
    SLOT2_OFFSET = SLOT1_OFFSET + SUM_SIZE + SLOT_SIZE,
    MEMORY_SIZE = SLOT2_OFFSET + SUM_SIZE + SLOT_SIZE,
};

void DownloadUpdate(uint8_t *flash_memory, bool *isUpdating);
bool VerifyUpdate(const uint8_t* flash_memory, const size_t slot);
void Boot(uint8_t* flash_memory);

static int write_budget = -1;
static int writes_done = 0;

static void flash_write(uint8_t* flash, const size_t index, const uint8_t value) {
    if (write_budget == 0) return;
    if (write_budget > 0) write_budget--;
    writes_done++;
    flash[index] = value;
}

static const uint8_t *test_input = NULL;
static size_t test_input_len = 0;
static size_t test_input_pos = 0;

enum { IMAGE_SIZE = SUM_SIZE + SLOT_SIZE, MAX_WRITES = 64 };

static const uint8_t OLD_IMAGE[IMAGE_SIZE] = {11, 1, 2, 3, 4};
static const uint8_t NEW_IMAGE[IMAGE_SIZE] = {5, 1, 1, 1, 1};

static const uint8_t START_SLOT1[MEMORY_SIZE] = {SLOT1, 11, 1, 2, 3, 4, 9, 2, 2, 2, 2};
static const uint8_t START_SLOT2[MEMORY_SIZE] = {SLOT2, 9, 2, 2, 2, 2, 11, 1, 2, 3, 4};

typedef enum { BOOTED_NOTHING, BOOTED_OLD, BOOTED_NEW } Booted;
static const char *BOOTED_NAMES[] = {"nothing valid", "old image", "new image"};

static int RunUpdateWithCut(uint8_t *flash, const uint8_t *start, int budget) {
    memcpy(flash, start, MEMORY_SIZE);
    test_input = NEW_IMAGE;
    test_input_len = IMAGE_SIZE;
    test_input_pos = 0;
    bool isUpdating = false;

    writes_done = 0;
    write_budget = budget;
    DownloadUpdate(flash, &isUpdating);
    int writes = writes_done;

    write_budget = -1;
    Boot(flash);
    return writes;
}

static Booted BootedImage(const uint8_t *flash) {
    size_t slot;
    switch (flash[SLOT_FLAG_INDEX]) {
        case SLOT1: slot = SLOT1_OFFSET; break;
        case SLOT2: slot = SLOT2_OFFSET; break;
        default:    return BOOTED_NOTHING;
    }
    if (memcmp(&flash[slot], OLD_IMAGE, IMAGE_SIZE) == 0) return BOOTED_OLD;
    if (memcmp(&flash[slot], NEW_IMAGE, IMAGE_SIZE) == 0) return BOOTED_NEW;
    return BOOTED_NOTHING;
}

typedef struct {
    const char *name;
    int total;
    Booted uncut;
    Booted cut[MAX_WRITES];
    int failures;
} Scenario;

static void RunScenario(Scenario *s, const uint8_t *start) {
    uint8_t flash[MEMORY_SIZE];
    s->failures = 0;

    s->total = RunUpdateWithCut(flash, start, -1);
    s->uncut = BootedImage(flash);
    if (s->uncut != BOOTED_NEW) s->failures++;

    if (s->total >= MAX_WRITES) {
        s->failures++;
        s->total = MAX_WRITES - 1;
    }

    for (int n = 0; n <= s->total; n++) {
        RunUpdateWithCut(flash, start, n);
        s->cut[n] = BootedImage(flash);
        if (s->cut[n] == BOOTED_NOTHING) s->failures++;
    }
    test_input = NULL;
}

static void PrintScenario(const Scenario *s) {
    printf("\n=== %s ===\n", s->name);
    printf("No cut (%d writes):  %-13s %s\n", s->total, BOOTED_NAMES[s->uncut],
           s->uncut == BOOTED_NEW ? "PASS" : "FAIL");
    for (int n = 0; n <= s->total; n++) {
        printf("Cut after %d writes: %-13s %s\n", n, BOOTED_NAMES[s->cut[n]],
               s->cut[n] != BOOTED_NOTHING ? "PASS" : "FAIL");
    }
}

static int RunPowerCutTests(void) {
    Scenario into_slot2 = {.name = "Update into slot 2"};
    Scenario into_slot1 = {.name = "Update into slot 1"};
    RunScenario(&into_slot2, START_SLOT1);
    RunScenario(&into_slot1, START_SLOT2);

    PrintScenario(&into_slot2);
    PrintScenario(&into_slot1);
    int failures = into_slot2.failures + into_slot1.failures;
    printf("\n%d failing\n", failures);
    return failures;
}

int main(int argc, char *argv[]) {
    if (argc > 1 && strcmp(argv[1], "test") == 0) {
        return RunPowerCutTests() == 0 ? EXIT_SUCCESS : EXIT_FAILURE;
    }

    uint8_t flash_memory[MEMORY_SIZE] = {SLOT1, 11, 1, 2, 3, 4, 0xFF, 0, 0, 0, 0};
    bool isUpdating = false;

    //Main CPU loop
    while (1) {
        Boot(flash_memory);
        DownloadUpdate(flash_memory, &isUpdating);
    }

    return 0;
}

static bool ReadByte(const char *message, uint8_t *out) {
    if (test_input != NULL) {
        if (test_input_pos >= test_input_len) return false;
        *out = test_input[test_input_pos++];
        return true;
    }

    fputs(message, stdout);

    int result = scanf("%hhu", out);
    if (result == 1) {
        return true;
    }
    if (result == EOF) {
        exit(EXIT_FAILURE);
    }

    int c;
    while ((c = getchar()) != '\n' && c != EOF) {}
    return false;
}

bool FindActiveSlot(const uint8_t* flash_memory, size_t *slot) {
    uint8_t flag = flash_memory[SLOT_FLAG_INDEX];
    switch (flag) {
        case SLOT1:
            *slot = SLOT2_OFFSET;
            return true;
        case SLOT2:
            *slot = SLOT1_OFFSET;
            return true;
        default:
            // Can never happen
            return false;
    }
}

size_t GetActiveSlot(const uint8_t* flash_memory) {
    uint8_t flag = flash_memory[SLOT_FLAG_INDEX];
    switch (flag) {
        case SLOT1:
            return SLOT1_OFFSET;
        case SLOT2:
            return SLOT2_OFFSET;
        case SLOT1_TRIAL:
            return SLOT1_OFFSET;
        case SLOT2_TRIAL:
            return SLOT2_OFFSET;
        default:
            if (VerifyUpdate(flash_memory, SLOT1_OFFSET)) {
                return SLOT1_OFFSET;
            }
            if (VerifyUpdate(flash_memory, SLOT2_OFFSET)) {
                return SLOT2_OFFSET;
            }
            exit(EXIT_FAILURE);
    }
}

void DownloadUpdate(uint8_t *flash_memory, bool *isUpdating) {
    //Is update already in progress? Not concurrent so could never happen but good practice
    if (*isUpdating) return;
    *isUpdating = true;

    // Slot to download into
    size_t ACTIVE_SLOT;
    if (!FindActiveSlot(flash_memory, &ACTIVE_SLOT)) {
        printf("Invalid active slot!\n");
        *isUpdating = false;
        return;
    }

    //Get update checksum
    uint8_t byte;
    if (!ReadByte("Input Sum: ", &byte)) {
        *isUpdating = false;
        return;
    }
    flash_write(flash_memory, ACTIVE_SLOT, byte);
    //Get Update bytes
    for (size_t i = SUM_SIZE; i < SLOT_SIZE+SUM_SIZE; i++) {
        if (!ReadByte("Input Byte: ", &byte)) {
            *isUpdating = false;
            return;
        }
        flash_write(flash_memory, ACTIVE_SLOT+i, byte);
    }

    if (!VerifyUpdate(flash_memory, ACTIVE_SLOT)) {
        printf("Update failed verification!\n");
        *isUpdating = false;
        return;
    }

    //Flip now that update is verified
    flash_write(flash_memory, SLOT_FLAG_INDEX, flash_memory[SLOT_FLAG_INDEX] == SLOT1 ? SLOT2_TRIAL : SLOT1_TRIAL);

    *isUpdating = false;

    // Restart
    Boot(flash_memory);

    printf("New memory: ");
    for (size_t i = 0; i < MEMORY_SIZE; i++) {
        printf("%hhu ", flash_memory[i]);
    }
    printf("\n");
}

bool VerifyUpdate(const uint8_t *flash_memory, size_t slot) {
    uint8_t sum = 1;
    for (size_t i = SUM_SIZE; i < SLOT_SIZE + SUM_SIZE; i++) {
        sum += flash_memory[slot + i];
    }
    return sum == flash_memory[slot];
}

void Rollback(uint8_t* flash_memory) {
    printf("Boot failed!\n");
    if (flash_memory[SLOT_FLAG_INDEX] == SLOT1_TRIAL_ACTIVATED) {
        flash_write(flash_memory, SLOT_FLAG_INDEX, SLOT2);
    } else if (flash_memory[SLOT_FLAG_INDEX] == SLOT2_TRIAL_ACTIVATED) {
        flash_write(flash_memory, SLOT_FLAG_INDEX, SLOT1);
    }
}

static void CheckAndRepair(uint8_t* flash_memory, const size_t ACTIVE_SLOT) {
    if (ACTIVE_SLOT == SLOT1_OFFSET && flash_memory[SLOT_FLAG_INDEX] >= STATE_COUNT) {
        flash_write(flash_memory, SLOT_FLAG_INDEX, SLOT1);
        return;
    }
    if (ACTIVE_SLOT == SLOT2_OFFSET && flash_memory[SLOT_FLAG_INDEX] >= STATE_COUNT) {
        flash_write(flash_memory, SLOT_FLAG_INDEX, SLOT2);
    }
}

void Boot(uint8_t* flash_memory) {
    if (flash_memory[SLOT_FLAG_INDEX] == SLOT1_TRIAL_ACTIVATED || flash_memory[SLOT_FLAG_INDEX] == SLOT2_TRIAL_ACTIVATED) {
        Rollback(flash_memory);
    }

    const size_t ACTIVE_SLOT = GetActiveSlot(flash_memory);

    CheckAndRepair(flash_memory, ACTIVE_SLOT);

    if (flash_memory[SLOT_FLAG_INDEX] == SLOT1_TRIAL) {
        flash_write(flash_memory, SLOT_FLAG_INDEX, SLOT1_TRIAL_ACTIVATED);
    } else if (flash_memory[SLOT_FLAG_INDEX] == SLOT2_TRIAL) {
        flash_write(flash_memory, SLOT_FLAG_INDEX, SLOT2_TRIAL_ACTIVATED);
    }

    for (size_t i = SUM_SIZE; i < SLOT_SIZE+SUM_SIZE; i++) {
        if (flash_memory[i + ACTIVE_SLOT] == 0) {
            Rollback(flash_memory);
            return;
        }
    }

    if (flash_memory[SLOT_FLAG_INDEX] == SLOT1_TRIAL_ACTIVATED) {
        flash_write(flash_memory, SLOT_FLAG_INDEX, SLOT1);
    } else if (flash_memory[SLOT_FLAG_INDEX] == SLOT2_TRIAL_ACTIVATED) {
        flash_write(flash_memory, SLOT_FLAG_INDEX, SLOT2);
    }

    printf("Boot successful!\n");
}