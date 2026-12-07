# Stage 1 design
two slots and rollback

## Partition layout (16 MB flash)
| Partition | Size   | Purpose                                  |
|-----------|--------|------------------------------------------|
| nvs       | 24 KB  | Settings: Wi-Fi credentials, device ID   |
| otadata   | 8 KB   | Which slot boots next, and its state     |
| phy_init  | 4 KB   | Radio calibration                        |
| ota_0     | 4 MB   | App slot A                               |
| ota_1     | 4 MB   | App slot B                               |

No factory partition: rollback is the safety net being tested.
About 8 MB stays free for later (stored health data).
Flash size set to 16 MB in menuconfig.

## Self-test
A new image gets one boot. It confirms itself only if, within 60 s:
1. Wi-Fi connects
2. The update server answers a manifest request
   Otherwise it marks itself invalid and reboots into the previous slot. Other issues, such as a crash or hang, before confirming also rolls back.
