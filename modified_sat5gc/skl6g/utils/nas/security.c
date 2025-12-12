#include <stdio.h>
#include <stdint.h>
#include <string.h>
#include <openssl/aes.h>
#include <openssl/cmac.h>
#include <openssl/evp.h>

// char* CalculateCMAC(uint8_t key[16], uint32_t count, uint8_t bearer, uint8_t direction, uint8_t msg[], size_t msg_len) {
//     // uint8_t key[16] = {0x75, 0x76, 0x07, 0x42, 0x57, 0x65, 0xad, 0xd1, 0x83, 0xf3, 0xf5, 0x51, 0xfe, 0x79, 0xe2, 0xdb};
//     // uint32_t count = 0x00000000;
//     // uint8_t bearer = 0x01;
//     // uint8_t direction = 0x01;
//     // uint8_t msg[] = {0x00, 0x7e, 0x00, 0x5d, 0x02, 0x00, 0x04, 0xf0, 0xf0, 0xf0, 0xf0, 0xe1, 0x36, 0x01, 0x00};
//     // size_t msg_len = sizeof(msg);
//     uint8_t m[msg_len + 8];
//     uint8_t mac[16];
//     size_t mac_len;
//     uint8_t padded_msg[16];
//     memset(padded_msg, 0, 15);
//     // Check if msg_len is less than 16
//     if (msg_len < 15) {
//         // Pad the msg with leading zeros
//         memcpy(&padded_msg[15 - msg_len], msg, msg_len);
//         msg_len = 15;
//     }

//     printf("-----------------Inside CalculateCMAC-----------------\n");
//     printf("count: %d\n", count);
//     printf("bearer: %d\n", bearer);
//     printf("direction: %d\n", direction);
//     printf("msg: ");
//     for (int i = 0; i < msg_len; i++) {
//         printf("%02x", padded_msg[i]);
//     }
//     printf("\n");
//     printf("msg_len: %d\n", msg_len);
//     printf("key: ");
//     for (int i = 0; i < sizeof(key); i++) {
//         printf("%02x", key[i]);
//     }
//     printf("\n");
//     printf("key_len: %d\n", sizeof(key));
//     printf("-----------------Outside CalculateCMAC-----------------\n");
   
//     char* hexMac = (char*)malloc(9); // 4 bytes MAC in hex + null terminator

//     // Initialize m with count and other parameters
//     memset(m, 0, sizeof(m));
//     m[0] = (count >> 24) & 0xFF;
//     m[1] = (count >> 16) & 0xFF;
//     m[2] = (count >> 8) & 0xFF;
//     m[3] = count & 0xFF;
//     m[4] = (bearer << 3) | (direction << 2);

//     // Copy msg to m
//     memcpy(m + 8, msg, msg_len);

//     // Calculate CMAC
//     CMAC_CTX* ctx = CMAC_CTX_new();
//     CMAC_Init(ctx, key, 16, EVP_aes_128_cbc(), NULL);
//     CMAC_Update(ctx, m, sizeof(m));
//     CMAC_Final(ctx, mac, &mac_len);
//     CMAC_CTX_free(ctx);

//     // Only take the first 4 bytes of the MAC
//     snprintf(hexMac, 9, "%02x%02x%02x%02x", mac[0], mac[1], mac[2], mac[3]);

//     // printf("%s\n", hexMac);
//     return hexMac; // Return C string
// }

// uint32_t CalculateCMAC(uint32_t key[], uint32_t count, uint8_t bearer, uint8_t direction, uint8_t* msg, uint32_t msg_len) {
uint32_t CalculateCMAC(uint8_t* key, uint32_t count, uint8_t bearer, uint8_t direction, uint8_t* data, uint32_t data_len) {
    // uint8_t key2[] = {0x75, 0x76, 0x07, 0x42, 0x57, 0x65, 0xad, 0xd1, 0x83, 0xf3, 0xf5, 0x51, 0xfe, 0x79, 0xe2, 0xdb};
    // uint32_t count = 0x00000000;
    // uint8_t bearer = 0x01;
    // uint8_t direction = 0x01;
    // uint8_t data[] = {0x00, 0x7e, 0x00, 0x5d, 0x02, 0x00, 0x04, 0xf0, 0xf0, 0xf0, 0xf0, 0xe1, 0x36, 0x01, 0x00};
    // uint32_t data_len = (uint32_t)sizeof(data);
    
    printf("-----------------Inside CalculateCMAC-----------------\n");
    printf("count: %d\n", count);
    printf("bearer: %d\n", bearer);
    printf("direction: %d\n", direction);
    // printf("data_len: %d\n", (uint32_t)sizeof(data));
    printf("receive data_len: %d\n", data_len);
    
    printf("key:");
    uint32_t key_len = 16;
    for (size_t i = 0; i < key_len; i++) {
        printf("%02x", key[i]);
    }
    printf("\n");
    printf("data:");
    for (size_t i = 0; i < data_len; i++) {
        printf("%02x", data[i]);
    }
    printf("\n");
    uint8_t m[data_len + 8];
    uint8_t mac[16];
    size_t mac_len;
    uint32_t result;
    // char* hexMac = (char*)malloc(9); // 4 bytes MAC in hex + null terminator

    // Initialize m with count and other parameters
    memset(m, 0, sizeof(m));
    m[0] = (count >> 24) & 0xFF;
    m[1] = (count >> 16) & 0xFF;
    m[2] = (count >> 8) & 0xFF;
    m[3] = count & 0xFF;
    m[4] = (bearer << 3) | (direction << 2);

    // Copy data to m
    memcpy(m + 8, data, data_len);

    // Calculate CMAC
    CMAC_CTX* ctx = CMAC_CTX_new();
    // CMAC_Init(ctx, key, sizeof(key), EVP_aes_128_cbc(), NULL);
    CMAC_Init(ctx, key, 16, EVP_aes_128_cbc(), NULL);
    CMAC_Update(ctx, m, sizeof(m));
    CMAC_Final(ctx, mac, &mac_len);
    CMAC_CTX_free(ctx);

    // Only take the first 4 bytes of the MAC and convert to uint32_t
    result = ((uint32_t)mac[0] << 24) | ((uint32_t)mac[1] << 16) | ((uint32_t)mac[2] << 8) | (uint32_t)mac[3];

    printf("result = %08x\n", result);
    printf("-----------------Outside CalculateCMAC-----------------\n");
    return result; // Return uint32_t value
}

