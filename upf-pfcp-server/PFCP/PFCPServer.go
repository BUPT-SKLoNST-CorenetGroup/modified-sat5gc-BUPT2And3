package pfcp

/*
#cgo linux LDFLAGS: -lrt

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

//-----------------cgo_mmap----------------------------
#define FILE_MODE (S_IRUSR | S_IWUSR | S_IRGRP | S_IROTH)

int my_shm_new(char *name) {
    //shm_unlink(name);
    return shm_open(name, O_RDWR|O_CREAT|O_EXCL, FILE_MODE);
}

int my_shm_open(char *name) {
    return shm_open(name, O_RDWR, FILE_MODE);
}

void my_shm_free(char *name){
    shm_unlink(name);
}

//------------------cgo_shm-------------------------
int my_shmmem_open(char *file,int size,int open_flag){
    int shm_id;
    key_t key;
    key = ftok(file, 0x111);
    if(key == -1){
        return -1;
    }
    if(open_flag)
        shm_id = shmget(key, size, IPC_CREAT|IPC_EXCL|0600);
    else
        shm_id = shmget(key, 0, 0);
    if(shm_id == -1){
        return -1;
    }
    return shm_id;
}

int my_shmmem_rm(int shm_id){
    shmctl(shm_id, IPC_RMID, NULL);
    return 0;
}

void writeToAddr(void *dest, char *str, int len) {
	memcpy(dest,str,len);
}


union semun {
    int val;
    struct semid_ds *buf;
    unsigned short *array;
};

int getSemid (key_t key) {
	return semget(key,1,0666|IPC_CREAT);
}

// 将信号量sem_id设置为init_value
int init_sem(int sem_id,int init_value) {
    union semun sem_union;
    sem_union.val=init_value;
    if (semctl(sem_id,0,SETVAL,sem_union)==-1) {
        perror("Sem init");
        exit(1);
    }
    return 0;
}
// 删除sem_id信号量
int del_sem(int sem_id) {
    union semun sem_union;
    if (semctl(sem_id,0,IPC_RMID,sem_union)==-1) {
        perror("Sem delete");
        exit(1);
    }
    return 0;
}
// 对sem_id执行p操作
int sem_p(int sem_id) {
    struct sembuf sem_buf;
    sem_buf.sem_num=0;//信号量编号
    sem_buf.sem_op=-1;//P操作
    sem_buf.sem_flg=SEM_UNDO;//系统退出前未释放信号量，系统自动释放
    if (semop(sem_id,&sem_buf,1)==-1) {
        perror("Sem P operation");
        exit(1);
    }
    return 0;
}
// 对sem_id执行V操作
int sem_v(int sem_id) {
    struct sembuf sem_buf;
    sem_buf.sem_num=0;
    sem_buf.sem_op=1;//V操作
    sem_buf.sem_flg=SEM_UNDO;
    if (semop(sem_id,&sem_buf,1)==-1) {
        perror("Sem V operation");
        exit(1);
    }
    return 0;
}

*/
import "C"

import (
	"encoding/json"
	"fmt"
	"unsafe"

	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/hslam/ftok"
	"github.com/wmnsk/go-pfcp/message"
)

type pfcpAssociationStatus int

const (
	waitForAssociation pfcpAssociationStatus = iota
	acceptAssociation
	gracefullyQuit
)

type nodeInfo struct {
	nodeId   string
	nodeType uint8
}

const (
	BUCPMask  uint16 = 1
	DDNDMask  uint16 = BUCPMask << 1
	DLBDMask  uint16 = BUCPMask << 2
	TRSTMask  uint16 = BUCPMask << 3
	FTUPMask  uint16 = BUCPMask << 4
	PFDMMask  uint16 = BUCPMask << 5
	HEEUMask  uint16 = BUCPMask << 6
	TREUMask  uint16 = BUCPMask << 7
	EMPUMask  uint16 = BUCPMask << 8
	PDIUMask  uint16 = BUCPMask << 9
	UDBCMask  uint16 = BUCPMask << 10
	QUOACMask uint16 = BUCPMask << 11
)

type PFCPServer struct {
	conn   *net.UDPConn
	n4Addr net.IP
	fqdn   string

	associations       map[nodeInfo]*PFCPAssociation
	upFunctionFeatures uint16

	curUPSEID uint64
	//key是UP-SEID
	sessions    map[uint64]*PFCPSession
	maxSession  int
	sessionLock sync.RWMutex

	cpPlaneIPAddr                     net.IP
	userPlaneIPAddr                   net.IP
	supportedNetworkInstanceSpecified bool
	supportedNetworkInstance          string
	supportedSourceInterfaceSpecified bool
	supportedSourceInterface          uint8
	teidRange                         uint8

	resendDuration     time.Duration
	reqTickerMap       map[int]*time.Ticker
	reqGetResponse     map[int]bool
	reqGetResponseLock map[int]*sync.Mutex

	sem_key int
	sem_id  int
	shmmap  ShmMem
}

type ShmMem struct {
	filename string
	size     int
	shmid    int
	pointer  unsafe.Pointer
}

func NewShmMem(pathfilename string, shm_size ...int) *ShmMem {
	shm_size1 := 4096 //默认共享内存大小4k
	if shm_size != nil {
		shm_size1 = shm_size[0]
	}
	shmm := ShmMem{filename: pathfilename, size: shm_size1, shmid: 0}
	return &shmm
}

func (shm *ShmMem) initShmit() {
	filename := C.CString(shm.filename)
	defer C.free(unsafe.Pointer(filename))
	shm.shmid = int(C.my_shmmem_open(filename, C.int(shm.size), C.int(1)))
	if shm.shmid < 0 {
		shm.shmid = int(C.my_shmmem_open(filename, C.int(shm.size), C.int(0)))
	}
	if shm.shmid < 0 {
		fmt.Println("open share memery failed!")
		panic("open share memery failed! ")
	}
}

func (shm *ShmMem) GetWritePointer() unsafe.Pointer {
	addr := C.shmat(C.int(shm.shmid), nil, 0)
	shm.pointer = unsafe.Pointer(addr)
	return shm.pointer
}

func (shm *ShmMem) Close() {
	C.shmdt(shm.pointer)
}

func (shm *ShmMem) Remove() {
	C.my_shmmem_rm(C.int(shm.shmid))
}

func (s *PFCPServer) Init() {
	s.associations = make(map[nodeInfo]*PFCPAssociation)
	s.sessionLock = sync.RWMutex{}
	s.maxSession = 1000
	s.sessions = make(map[uint64]*PFCPSession)
	s.curUPSEID = 1

	var err error

	s.sem_key, err = ftok.Ftok("/home", 0x22)
	if err != nil {
		fmt.Printf("error when generating the sem_key")
		os.Exit(1)
	}
	s.sem_id = (int)(C.getSemid(C.key_t(s.sem_key)))
	C.init_sem(C.int(s.sem_id), C.int(1))
	s.shmmap = *NewShmMem("/", 10*1024*1024)
}

func (s *PFCPServer) Work() {
	s.shmmap.initShmit()
	defer s.shmmap.Remove()
	defer s.shmmap.Close()
	defer C.del_sem(C.int(s.sem_id))
	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.8:8805")
	if err != nil {
		log.Fatal("PFCPServer Initializion failed")
		return
	}
	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatal("")
		return
	}
	for {
		buf := make([]byte, 3500)
		n, sender, err := conn.ReadFromUDP(buf)
		if err != nil {
			log.Fatal("")
			return
		}
		ComingPFCP, err := message.Parse(buf[:n])
		fmt.Println(ComingPFCP)
		//fmt.Println(buf)
		if err != nil {
			//deal with the error
			log.Fatal("")
			return
		}
		go s.handleComingPFCP(conn, sender, &ComingPFCP)
		//start a new Handler function
	}
}

type jsonObj map[string]interface{}
type ans struct {
	Pdrs      []jsonObj
	Fars      []jsonObj
	Timestamp int64
}

func (s *PFCPServer) updateRules() {
	C.sem_p(C.int(s.sem_id))
	defer C.sem_v(C.int(s.sem_id))
	log.Printf("sem_ley:%v\n", s.sem_key)
	log.Printf("sem_id:%v\n", s.sem_id)

	stdPdrs := make([]jsonObj, 0)
	stdFars := make([]jsonObj, 0)
	for _, sess := range s.sessions {
		pdrs, fars := sess.GetPdrsAndFars()
		for _, sgl := range pdrs {
			fmt.Println(sgl.Pdi)
			t := jsonObj{
				"id":                        sgl.Id,
				"far_id":                    sgl.FarId,
				"outer_header_removal_desc": sgl.OuterHeaderRemovalDescription,
				"ue_ip":                     sgl.Pdi.UE_IP.IPv4Address,
				"network_instance":          sgl.Pdi.NetworkInstance,
				"pdi": jsonObj{
					"source_interface": sgl.Pdi.SourceInterface,
					"fteid":            sgl.Pdi.Local_FTEID.TEID,
				},
			}
			stdPdrs = append(stdPdrs, t)
		}
		for _, sgl := range fars {
			t := jsonObj{
				"id":           sgl.ID,
				"apply_action": sgl.ApplyAction,
				"fwd_param": jsonObj{
					"dest_interface":                sgl.FwdParameter.DestInterface,
					"outer_header_creation_desc":    sgl.FwdParameter.OuterHeaderCreation.OuterHeaderCreationDescription,
					"outer_header_creation_ip4addr": sgl.FwdParameter.OuterHeaderCreation.IPv4Address,
					"port_number":                   sgl.FwdParameter.OuterHeaderCreation.PortNumber,
					"teid":                          sgl.FwdParameter.OuterHeaderCreation.TEID,
				},
			}
			stdFars = append(stdFars, t)
		}
	}
	for _, sgl := range stdPdrs {
		fmt.Println(sgl)
	}
	for _, sgl := range stdFars {
		fmt.Println(sgl)
	}
	t := time.Now().Unix()
	ans := ans{
		Pdrs:      stdPdrs,
		Fars:      stdFars,
		Timestamp: t,
	}
	jsons, err := json.Marshal(ans)
	if err == nil {
		fmt.Println(string(jsons))
	} else {
		fmt.Println(err)
	}

	jsonString := string(jsons)
	jsonCstring := C.CString(jsonString)
	defer C.free(unsafe.Pointer(jsonCstring))
	writeAddr := s.shmmap.GetWritePointer()
	fmt.Printf("writing addr:%v", writeAddr)
	C.writeToAddr(writeAddr, jsonCstring, C.int(len(jsonString)))
}
