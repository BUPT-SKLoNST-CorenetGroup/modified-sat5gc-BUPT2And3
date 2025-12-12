package models

/*
*未使用
 */
type Suci struct {
	//0——IMSI,1——Network Access Identifier(NAI),2 to 7——特殊值，未来使用
	//类型应为int，方便起见，设置为string
	SuciType string `json:"suciType"`

	//如果SUPI类型是IMSI，则HomeNetworkIdentifier = MCC + MNC
	//如果SUPI类型是Network Access Identifier(NAI)，则HomeNetworkIdentifier由域名组成，比如e.g. user@techno.com
	HomeNetworkIdentifier string `json:"homeNetworkIdentifier"`

	//home network operator 分配的1-4个十进制数字，由USIM提供
	RoutingIndicator string `json:"routingIndicator"`

	//值范围从0——15的4 bits组成
	ProtectionSchemeIdentifier string `json:"protectionSchemeIdentifier"`

	//值范围从0——255
	HomeNetworkPublicKeyIdentifier string `json:"homeNetworkPublicKeyIdentifier"`

	//变长字符串或十六进制数字，取决于使用的保护方案
	ProtectionSchemeOutput string `json:"protectionSchemeOutput"`
}
