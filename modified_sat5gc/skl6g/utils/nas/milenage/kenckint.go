package milenage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io/ioutil"
	"os"
	"regexp"
)

const (
	FC_FOR_CK_PRIME_IK_PRIME_DERIVATION  = "20"
	FC_FOR_KSEAF_DERIVATION              = "6C"
	FC_FOR_RES_STAR_XRES_STAR_DERIVATION = "6B"
	FC_FOR_KAUSF_DERIVATION              = "6A"
	FC_FOR_KAMF_DERIVATION               = "6D"
	FC_FOR_KGNB_KN3IWF_DERIVATION        = "6E"
	FC_FOR_NH_DERIVATION                 = "6F"
	FC_FOR_ALGORITHM_KEY_DERIVATION      = "69"
	FC_FOR_KTIPSEC_KTNAP_DERIVATION      = "84"
)

const (
	NNASEncAlg uint8 = 0x01
	NNASIntAlg uint8 = 0x02
	NRRCEncAlg uint8 = 0x03
	NRRCIntAlg uint8 = 0x04
	NUpEncAlg  uint8 = 0x05
	NUpIntAlg  uint8 = 0x06
)

const (
	AccessType3GPP    uint8 = 0x01
	AccessTypeNon3GPP uint8 = 0x02
)

func KDFLen(input []byte) []byte {
	r := make([]byte, 2)
	binary.BigEndian.PutUint16(r, uint16(len(input)))
	return r
}

func GetKDFValue(key []byte, FC string, param ...[]byte) ([]byte, error) {
	kdf := hmac.New(sha256.New, key)

	var S []byte
	if STmp, err := hex.DecodeString(FC); err != nil {
		return nil, fmt.Errorf("GetKDFValue FC decode failed: %+v", err)
	} else {
		S = STmp
	}

	for _, p := range param {
		S = append(S, p...)
	}

	if _, err := kdf.Write(S); err != nil {
		return nil, fmt.Errorf("GetKDFValue KDF write failed: %+v", err)
	}
	sum := kdf.Sum(nil)
	return sum, nil
}

func DerivateKamf(SQNstr string) ([]byte, string) {
	SQN, _ := hex.DecodeString(SQNstr)
	fmt.Println("SQN in DerivateKamf:", SQN)
	ckik := []byte{173, 137, 247, 239, 244, 197, 116, 235, 215, 210, 206, 188, 240, 132, 44, 160, 80, 17, 154, 159, 94, 8, 143, 236, 242, 120, 255, 116, 254, 252, 191, 53}
	snNamebyte := []byte{53, 71, 58, 109, 110, 99, 48, 48, 48, 46, 109, 99, 99, 52, 54, 48, 46, 51, 103, 112, 112, 110, 101, 116, 119, 111, 114, 107, 46, 111, 114, 103}
	// SQN = []byte{0x00, 0x00, 0x00, 0x02, 0x00, 0x1a}
	AK := []byte{0xd1, 0x48, 0x01, 0x04, 0x58, 0x03}

	// fmt.Println("================================kausf================================")
	// fmt.Println("\n")
	FC := FC_FOR_KAUSF_DERIVATION
	P0 := []byte(snNamebyte)

	SQNxorAK := make([]byte, 6)
	for i := 0; i < len(SQN); i++ {
		SQNxorAK[i] = SQN[i] ^ AK[i]
	}
	P1 := SQNxorAK
	Kausf, err := GetKDFValue(ckik, FC, P0, KDFLen(P0), P1, KDFLen(P1))
	if err != nil {
		fmt.Println("GetKDFValue error: %+v", err)
	}
	fmt.Printf("Kausf: %+v\n", hex.EncodeToString(Kausf))
	fmt.Println("\n")

	// fmt.Println("================================ksesf================================")
	// fmt.Println("\n")
	P0 = []byte(snNamebyte)
	Kseaf, err := GetKDFValue(Kausf, FC_FOR_KSEAF_DERIVATION, P0, KDFLen(P0))
	if err != nil {
		fmt.Println("GetKDFValue error: %+v", err)
	}

	supiRegexp, err := regexp.Compile("(?:imsi|supi)-([0-9]{5,15})")
	if err != nil {
		fmt.Println("regexp Compile error: %+v", err)
	}
	supi := "imsi-460001004204163"
	groups := supiRegexp.FindStringSubmatch(supi)
	fmt.Printf("Kseaf: %+v\n", hex.EncodeToString(Kseaf))
	// fmt.Println("\n")

	// fmt.Println("================================kamf================================")
	// fmt.Println("\n")
	P0 = []byte(groups[1])
	L0 := KDFLen(P0)
	P1 = []byte{0x00, 0x00}
	L1 := KDFLen(P1)

	Kamf, err := GetKDFValue(Kseaf, FC_FOR_KAMF_DERIVATION, P0, L0, P1, L1)
	if err != nil {
		fmt.Println("GetKDFValue error: %+v", err)
	}
	fmt.Printf("Kamf: %+v\n", hex.EncodeToString(Kamf))
	fmt.Println("\n")
	return Kamf, hex.EncodeToString(Kamf)
}

func DerivateAlgKey(kamf []byte) (string, string, []byte, []byte) {

	// fmt.Println("================================kenc kint================================")
	// fmt.Println("\n")
	// Security Key
	P0 := []byte{NNASEncAlg}
	L0 := KDFLen(P0)
	var CipheringAlg uint8 = 0x01
	var IntegrityAlg uint8 = 0x02
	P1 := []byte{CipheringAlg}
	L1 := KDFLen(P1)
	// fmt.Printf("P0: %+v\n", hex.EncodeToString(P0))
	// fmt.Printf("P1: %+v\n", hex.EncodeToString(P1))
	// fmt.Println("kenc L0:", L0)
	// fmt.Println("kenc L1:", L1)

	// 需要kamf!!
	kenc, err := GetKDFValue(kamf, FC_FOR_ALGORITHM_KEY_DERIVATION, P0, L0, P1, L1)
	if err != nil {
		fmt.Println("GetKDFValue error: %+v", err)
	}
	KnasEnc := make([]byte, 16)
	copy(KnasEnc[:], kenc[16:32])

	// Integrity Key
	P0 = []byte{NNASIntAlg}
	L0 = KDFLen(P0)
	P1 = []byte{IntegrityAlg}
	L1 = KDFLen(P1)
	// fmt.Printf("P0: %+v\n", hex.EncodeToString(P0))
	// fmt.Printf("P1: %+v\n", hex.EncodeToString(P1))
	// fmt.Println("kint L0:", L0)
	// fmt.Println("kint L1:", L1)

	kint, err := GetKDFValue(kamf, FC_FOR_ALGORITHM_KEY_DERIVATION, P0, L0, P1, L1)
	if err != nil {
		fmt.Println("GetKDFValue error: %+v", err)
	}
	KnasInt := make([]byte, 16)
	copy(KnasInt[:], kint[16:32])
	// fmt.Printf("Kenc: %+v\n", hex.EncodeToString(kenc))
	// fmt.Printf("Kint: %+v\n", hex.EncodeToString(kint))
	fmt.Printf("KnasEncstr: %+v\n", hex.EncodeToString(KnasEnc))
	fmt.Printf("KnasIntstr: %+v\n", hex.EncodeToString(KnasInt))
	return hex.EncodeToString(KnasEnc), hex.EncodeToString(KnasInt), KnasEnc, KnasInt
}

func DerivateAnKey(KamfBytes []byte) []byte {

	file, err := os.Open("../../config/count.txt")
	if err != nil {
		fmt.Println("无法打开文件:", err)
	}
	defer file.Close()

	content, err := ioutil.ReadAll(file)
	if err != nil {
		fmt.Println("读取文件内容错误:", err)
	}

	countStr := string(content)
	fmt.Println("countStr:", countStr)
	countBytes, _ := hex.DecodeString(countStr)
	fmt.Println("countBytes:", countBytes)

	var Kgnb []byte
	accessType := AccessType3GPP // Defalut 3gpp
	P0 := make([]byte, 4)
	count := binary.BigEndian.Uint32(countBytes)
	binary.BigEndian.PutUint32(P0, count)
	L0 := KDFLen(P0)
	// if anType == models.AccessType_NON_3_GPP_ACCESS {
	// 	accessType = security.AccessTypeNon3GPP
	// }
	P1 := []byte{accessType}
	L1 := KDFLen(P1)

	key, err := GetKDFValue(KamfBytes, FC_FOR_KGNB_KN3IWF_DERIVATION, P0, L0, P1, L1)
	if err != nil {
		fmt.Println(err)
	}
	switch accessType {
	case AccessType3GPP:
		Kgnb = key
	case 0:
		fmt.Println("Non-3GPP access")
	}
	return Kgnb
}

func Kenckint(SQN string) (string, string, []byte, []byte) {
	// snNamebyte := []byte{53,71,58,109,110,99,48,48,48,46,109,99,99,52,54,48,46,51,103,112,112,110,101,116,119,111,114,107,46,111,114,103}
	// snNamestr := string(snNamebyte)
	kamfbyte, _ := DerivateKamf(SQN)
	// fmt.Println("main get return kamf:", kamf)
	KnasEncstr, KnasIntstr, KnasEnc, KnasInt := DerivateAlgKey(kamfbyte)
	// fmt.Println("main get return KnasEncstr:", KnasEncstr)
	// fmt.Println("main get return KnasIntstr:", KnasIntstr)
	// fmt.Println("main get return KnasEnc:", KnasEnc)
	// fmt.Println("main get return KnasInt:", KnasInt)
	return KnasEncstr, KnasIntstr, KnasEnc, KnasInt
}
