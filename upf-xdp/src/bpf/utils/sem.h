#ifndef __SEM_H__
#define __SEM_H__

#include <fcntl.h>
#include <unistd.h>
#include <sys/mman.h>

#include <stdlib.h>
#include <stdio.h>
#include <string.h>
#include <sys/types.h>
#include <sys/sem.h>
#include <sys/shm.h>
#include <sys/ipc.h>

union semun {
    int val;
    struct semid_ds *buf;
    unsigned short *array;
};

int del_sem(int sem_id);

int sem_p(int sem_id);

// 对sem_id执行V操作
int sem_v(int sem_id);

int my_shmmem_open(char *file,int size,int open_flag);
int my_shmmem_rm(int shm_id);

#endif /* __SEM_H__ */