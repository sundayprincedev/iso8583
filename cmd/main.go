package main

import (
	"fmt"
	"os"

	"github.com/sundayprincedev/iso8583"
	"github.com/sundayprincedev/iso8583/codec"
)

type InboundMessage []byte

func main() {

	var inbound = InboundMessage{
		0x04, 0x01, 0xF2, 0x3C, 0x00, 0x00, 0x08, 0xC0, 0x80, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00,
		0x00, 0x00, 0x16, 0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x50, 0x00, 0x00,
	}

	MTI, MTIErr := iso8583.MTIFromInbound(inbound)
	if MTIErr != nil {
		fmt.Println(MTIErr)
		os.Exit(1)
	}

	response, responseErr := MTI.RequestResponse()
	if responseErr != nil {
		fmt.Println(responseErr)
		os.Exit(1)
	}

	fmt.Println("The MTI: ", MTI.GetMTIMeaning())
	fmt.Println("Reponse to MTI: ", response)

	bitmap, bitmaperr := iso8583.ByteToBitmap(inbound)
	if bitmaperr != nil {
		fmt.Println(bitmaperr)
		os.Exit(1)
	}

	fields, fieldserr := bitmap.Fields()
	if fieldserr != nil {
		fmt.Println(fieldserr)
		os.Exit(1)
	}

	fmt.Println("Fields Present: ", fields)

	testData := []byte{
		0x4C, 0x41, 0x47, 0x30, 0x30, 0x30, 0x34, 0x32,
	}

	rs, re := codec.BytesToValue(41, 0, testData)
	fmt.Println(rs, re)
}
