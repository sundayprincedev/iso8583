package iso8583

import "fmt"

type Version string

const (
	Version1987 Version = "0"
	Version1993 Version = "1"
	Version2003 Version = "2"
)

func (c Version) Valid() bool {
	switch c {
	case Version1987,
		Version1993,
		Version2003:
		return true
	default:
		return false
	}
}

type Class string

const (
	ClassAuthorization     Class = "1"
	ClassFinancial         Class = "2"
	ClassReversal          Class = "4"
	ClassNetworkManagement Class = "8"
)

func (c Class) Valid() bool {
	switch c {
	case ClassAuthorization,
		ClassFinancial,
		ClassReversal,
		ClassNetworkManagement:
		return true
	default:
		return false
	}
}

type Function string

const (
	FunctionRequest        Function = "0"
	FunctionResponse       Function = "1"
	FunctionAdvice         Function = "2"
	FunctionAdviceResponse Function = "3"
)

func (c Function) Valid() bool {
	switch c {
	case FunctionAdvice,
		FunctionAdviceResponse,
		FunctionRequest,
		FunctionResponse:
		return true
	default:
		return false
	}
}

type Origin string

const (
	OriginAcquirer       Origin = "0"
	OriginAcquirerRepeat Origin = "1"
	OriginIssuer         Origin = "2"
	OriginIssuerRepeat   Origin = "3"
	OriginOthers         Origin = "4"
	OriginOthersRepeat   Origin = "5"
)

func (o Origin) Valid() bool {
	switch o {
	case OriginAcquirer,
		OriginAcquirerRepeat,
		OriginIssuer,
		OriginIssuerRepeat,
		OriginOthers,
		OriginOthersRepeat:
		return true
	default:
		return false
	}
}

type MTI struct {
	Version
	Class
	Function
	Origin
}

type ApprovedInboundMTI string

const (
	// Authorization
	MTI0100 ApprovedInboundMTI = "0100"
	MTI0101 ApprovedInboundMTI = "0101"
	MTI0120 ApprovedInboundMTI = "0120"
	MTI0121 ApprovedInboundMTI = "0121"

	// Financial
	MTI0200 ApprovedInboundMTI = "0200"
	MTI0201 ApprovedInboundMTI = "0201"
	MTI0220 ApprovedInboundMTI = "0220"
	MTI0221 ApprovedInboundMTI = "0221"

	// Reversal
	MTI0400 ApprovedInboundMTI = "0400"
	MTI0401 ApprovedInboundMTI = "0401"
	MTI0420 ApprovedInboundMTI = "0420"
	MTI0421 ApprovedInboundMTI = "0421"

	// Network management
	MTI0800 ApprovedInboundMTI = "0800"
	MTI0801 ApprovedInboundMTI = "0801"
	MTI0820 ApprovedInboundMTI = "0820"
	MTI0821 ApprovedInboundMTI = "0821"
)

func (a ApprovedInboundMTI) Valid() bool {
	switch a {
	case MTI0100, MTI0101, MTI0120, MTI0121,
		MTI0200, MTI0201, MTI0220, MTI0221,
		MTI0400, MTI0401, MTI0420, MTI0421,
		MTI0800, MTI0801, MTI0820, MTI0821:
		return true
	default:
		return false
	}
}

type ApprovedResponseMTI string

const (
	// Authorization
	MTI0110 ApprovedResponseMTI = "0110"
	MTI0130 ApprovedResponseMTI = "0130"

	// Financial
	MTI0210 ApprovedResponseMTI = "0210"
	MTI0230 ApprovedResponseMTI = "0230"

	// Reversal
	MTI0410 ApprovedResponseMTI = "0410"
	MTI0430 ApprovedResponseMTI = "0430"

	// Network management
	MTI0810 ApprovedResponseMTI = "0810"
	MTI0830 ApprovedResponseMTI = "0830"
)

func (r ApprovedResponseMTI) Valid() bool {
	switch r {
	case MTI0110, MTI0130,
		MTI0210, MTI0230,
		MTI0410, MTI0430,
		MTI0810, MTI0830:
		return true
	default:
		return false
	}
}

type AuthorizedRequestToResponseType map[ApprovedInboundMTI]ApprovedResponseMTI

var AuthorizedRequestToResponse AuthorizedRequestToResponseType = AuthorizedRequestToResponseType{
	// Authorization
	MTI0100: MTI0110,
	MTI0101: MTI0110,
	MTI0120: MTI0130,
	MTI0121: MTI0130,

	// Financial
	MTI0200: MTI0210,
	MTI0201: MTI0210,
	MTI0220: MTI0230,
	MTI0221: MTI0230,

	// Reversal
	MTI0400: MTI0410,
	MTI0401: MTI0410,
	MTI0420: MTI0430,
	MTI0421: MTI0430,

	// Network management
	MTI0800: MTI0810,
	MTI0801: MTI0810,
	MTI0820: MTI0830,
	MTI0821: MTI0830,
}

func (m *MTI) ValidateFormat() error {
	if m == nil {
		return fmt.Errorf("empty mti")
	}
	parts := [4]string{string(m.Version), string(m.Class), string(m.Function), string(m.Origin)}
	for i, p := range parts {
		if len(p) != 1 || p[0] < '0' || p[0] > '9' {
			return fmt.Errorf("invalid mti digit at position %d: %q", i, p)
		}
	}
	return nil
}

func (m *MTI) Validate() error {
	if m == nil {
		return fmt.Errorf("empty mti")
	}

	if m.Version == "" || m.Class == "" || m.Function == "" || m.Origin == "" {
		return fmt.Errorf("incomplete mti")
	}

	switch {
	case !m.Version.Valid():
		return fmt.Errorf("unknown message version: %q", m.Version)
	case !m.Origin.Valid():
		return fmt.Errorf("unknown message origin: %q", m.Origin)
	case !m.Class.Valid():
		return fmt.Errorf("unknown message class: %q", m.Class)
	case !m.Function.Valid():
		return fmt.Errorf("unknown message function: %q", m.Function)
	}

	code := ApprovedInboundMTI(buildMTIString(m))
	if !code.Valid() {
		return fmt.Errorf("unsupported MTI combination: %q", code)
	}

	//This is for general acq. not specific, so when we build simulators, then we start checking for explicit origin.

	return nil
}

func (m *MTI) RequestResponse() (ApprovedResponseMTI, error) {
	if validateErr := m.Validate(); validateErr != nil {
		return "", validateErr
	}

	inbound := ApprovedInboundMTI(buildMTIString(m))
	response, ok := AuthorizedRequestToResponse[inbound]
	if !ok {
		return "", fmt.Errorf("invalid request: %s", inbound)
	}

	return response, nil
}

func buildMTIString(m *MTI) string {
	return string(m.Version) + string(m.Class) + string(m.Function) + string(m.Origin)
}

func MTIFromInbound(inbound []byte) (*MTI, error) {
	if len(inbound) < 2 {
		return nil, fmt.Errorf("invalid inbound")
	}

	var digits [4]byte

	for i := 0; i < 2; i++ {
		leftdigit := inbound[i] >> 4
		rightdigit := inbound[i] & 0x0f
		if leftdigit > 9 || rightdigit > 9 {
			return nil, fmt.Errorf("invalid BCD digit in MTI byte %d: 0x%02x", i, inbound[i])
		}
		digits[i*2] = '0' + leftdigit
		digits[i*2+1] = '0' + rightdigit
	}

	mti := MTI{
		Version:  Version(digits[0:1]),
		Class:    Class(digits[1:2]),
		Function: Function(digits[2:3]),
		Origin:   Origin(digits[3:4]),
	}
	if err := mti.Validate(); err != nil {
		return nil, err
	}

	return &mti, nil
}

func (m *MTI) GetMTIMeaning() ApprovedInboundMTI {
	if m == nil {
		return ""
	}
	return ApprovedInboundMTI(buildMTIString(m))
}

func MTIToByte(m *MTI) ([]byte, error) {
	if m == nil {
		return nil, fmt.Errorf("empty mti")
	}

	if validErr := m.ValidateFormat(); validErr != nil {
		return nil, validErr
	}

	var mtiByte []byte

	ch1 := m.Version[0] - '0'
	ch2 := m.Class[0] - '0'
	ch3 := m.Function[0] - '0'
	ch4 := m.Origin[0] - '0'

	left1 := ch1 << 4
	pair1 := left1 | ch2
	left2 := ch3 << 4
	pair2 := left2 | ch4

	mtiByte = append(mtiByte, pair1, pair2)

	return mtiByte, nil
}
