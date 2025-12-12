package gtp

import (
	"fmt"
	"os/exec"
	"source/skl6g/utils/pfcp/context"
)

/*******************************************
*
* Function name	:	Add_GTP_U
* Description	: 	Convert PFCPSessionContext into bash command
* Parameter		:
*        @upf_side	PFCPSessionContext on the upf side
*        @ran_side	PFCPSessionContext on the ran side
* Return		:	no return
 *******************************************/

func Add_GTP_U(ran_side, upf_side *context.PFCPSessionContext) {
	fmt.Println(ran_side)
	fmt.Println(upf_side)

	output, err := exec.Command("/bin/sh", "-c", "sudo ./setup-tunnel.sh").CombinedOutput()

	if err != nil {
		fmt.Println("Error when running command. Output:")
		fmt.Println(string(output))
		fmt.Printf("Got command status: %s\n", err.Error())
	}
	fmt.Println(string(output))
}

// todo:
func Modify_GTP_U(upf_side, ran_side *context.PFCPSessionContext) {}

func Del_GTP_U(upf_side, ran_side *context.PFCPSessionContext) {}
