package context

import (
	"log"
	"sync"
)

var seidSMContextMap sync.Map

type SMContext struct {
	Ref string

	LocalSEID  uint64
	RemoteSEID uint64

	//Tunnel    *UPTunnel
	//BPManager *BPManager
	//NodeID(string form) to PFCP Session Context
	PFCPContext map[string]*PFCPSessionContext
	PFCPInitializationContext map[string]*PFCPSessionInitializationContext
}

func GetSMContextBySEID(SEID uint64) (smContext *SMContext) {
	if value, ok := seidSMContextMap.Load(SEID); ok {
		smContext = value.(*SMContext)
	}
	return
}

func NewSMContext(SEID uint64) (sm_context *SMContext) {
	sm_context = new(SMContext)
	sm_context.LocalSEID = SEID
	seidSMContextMap.Store(SEID, sm_context)

	return sm_context
}

func BuildGtpsession(smfcontext *PFCPSessionContext, upfcontext *PFCPSessionContext) {
	log.Printf("gtp build successful!")
}
