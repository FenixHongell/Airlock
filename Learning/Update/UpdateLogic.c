//
// Created by Fenix Hongell on 22.12.2026.
//

#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdbool.h>
#include <stdlib.h>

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

int main(void) {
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
    flash_memory[ACTIVE_SLOT] = byte;
    //Get Update bytes
    for (size_t i = SUM_SIZE; i < SLOT_SIZE+SUM_SIZE; i++) {
        if (!ReadByte("Input Byte: ", &byte)) {
            *isUpdating = false;
            return;
        }
        flash_memory[ACTIVE_SLOT + i] = byte;
    }

    if (!VerifyUpdate(flash_memory, ACTIVE_SLOT)) {
        printf("Update failed verification!\n");
        *isUpdating = false;
        return;
    }

    //Flip now that update is verified
    flash_memory[SLOT_FLAG_INDEX] = flash_memory[SLOT_FLAG_INDEX] == SLOT1 ? SLOT2_TRIAL : SLOT1_TRIAL;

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
        flash_memory[SLOT_FLAG_INDEX] = SLOT2;
    } else if (flash_memory[SLOT_FLAG_INDEX] == SLOT2_TRIAL_ACTIVATED) {
        flash_memory[SLOT_FLAG_INDEX] = SLOT1;
    }
}

static void CheckAndRepair(uint8_t* flash_memory, const size_t ACTIVE_SLOT) {
    if (ACTIVE_SLOT == SLOT1_OFFSET && flash_memory[SLOT_FLAG_INDEX] >= STATE_COUNT) {
        flash_memory[SLOT_FLAG_INDEX] = SLOT1;
        return;
    }
    if (ACTIVE_SLOT == SLOT2_OFFSET && flash_memory[SLOT_FLAG_INDEX] >= STATE_COUNT) {
        flash_memory[SLOT_FLAG_INDEX] = SLOT2;
    }
}

void Boot(uint8_t* flash_memory) {
    if (flash_memory[SLOT_FLAG_INDEX] == SLOT1_TRIAL_ACTIVATED || flash_memory[SLOT_FLAG_INDEX] == SLOT2_TRIAL_ACTIVATED) {
        Rollback(flash_memory);
    }

    const size_t ACTIVE_SLOT = GetActiveSlot(flash_memory);

    CheckAndRepair(flash_memory, ACTIVE_SLOT);

    if (flash_memory[SLOT_FLAG_INDEX] == SLOT1_TRIAL) {
        flash_memory[SLOT_FLAG_INDEX] = SLOT1_TRIAL_ACTIVATED;
    } else if (flash_memory[SLOT_FLAG_INDEX] == SLOT2_TRIAL) {
        flash_memory[SLOT_FLAG_INDEX] = SLOT2_TRIAL_ACTIVATED;
    }

    for (size_t i = SUM_SIZE; i < SLOT_SIZE+SUM_SIZE; i++) {
        if (flash_memory[i + ACTIVE_SLOT] == 0) {
            Rollback(flash_memory);
            return;
        }
    }

    if (flash_memory[SLOT_FLAG_INDEX] == SLOT1_TRIAL_ACTIVATED) {
        flash_memory[SLOT_FLAG_INDEX] = SLOT1;
    } else if (flash_memory[SLOT_FLAG_INDEX] == SLOT2_TRIAL_ACTIVATED) {
        flash_memory[SLOT_FLAG_INDEX] = SLOT2;
    }

    printf("Boot successful!\n");
}