package context

type UPFStatus int

const (
	NotAssociated           UPFStatus = 0
	HeartbeatSettingUp      UPFStatus = 1
	AssociatedSetUpSuccess  UPFStatus = 2
	SessionEstablishSuccess UPFStatus = 3
	SessionModifiedSuccess  UPFStatus = 4
)

type UPF struct {
	NodeID    string
	UPFStatus UPFStatus
}

var upfMap map[*UPF]string /*创建集合 */

func NewUPF(nodeId string) (upf *UPF) {
	upf = new(UPF)
	upf.NodeID = nodeId
	// Initialize context
	upf.UPFStatus = NotAssociated
	upfMap = make(map[*UPF]string)
	upfMap[upf] = nodeId

	return upf
}

func RetrieveUPFNodeByNodeID(nodeId string) (upf *UPF) {
	for upf := range upfMap {
		//fmt.Println(upfMap [upf])
		if upfMap[upf] == nodeId {
			return upf
		}
	}

	return upf
}
