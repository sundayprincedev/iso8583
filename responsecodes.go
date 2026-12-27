package iso8583

type ResponseCode string

const (
	RCApproved           ResponseCode = "00"
	RCInvalidCard        ResponseCode = "14"
	RCExpiredCard        ResponseCode = "54"
	RCIncorrectPIN       ResponseCode = "55"
	RCInsufficientFunds  ResponseCode = "51"
	RCExceedsAmountLimit ResponseCode = "61"
	RCDoNotHonor         ResponseCode = "05"
	RCIssuerInoperative  ResponseCode = "91"
	RCSystemMalfunction  ResponseCode = "96"
	RCDuplicate          ResponseCode = "94"
)

func (rc ResponseCode) Valid() bool {
	_, ok := ResponseCodeToInfo[rc]
	return ok
}

type ResponseCodeInfo struct {
	Description string
	CanRetry    bool
}

type ResponseCodeToInfoType map[ResponseCode]ResponseCodeInfo

var ResponseCodeToInfo ResponseCodeToInfoType = ResponseCodeToInfoType{
	RCApproved: {
		Description: "approved",
		CanRetry:    false,
	},
	RCInvalidCard: {
		Description: "invalid card number",
		CanRetry:    false,
	},
	RCExpiredCard: {
		Description: "expired card",
		CanRetry:    false,
	},
	RCIncorrectPIN: {
		Description: "incorrect PIN",
		CanRetry:    false,
	},
	RCInsufficientFunds: {
		Description: "insufficient funds",
		CanRetry:    false,
	},
	RCExceedsAmountLimit: {
		Description: "exceeds withdrawal amount limit",
		CanRetry:    false,
	},
	RCDoNotHonor: {
		Description: "do not honor",
		CanRetry:    false,
	},
	RCIssuerInoperative: {
		Description: "issuer or switch inoperative",
		CanRetry:    true,
	},
	RCSystemMalfunction: {
		Description: "system malfunction",
		CanRetry:    true,
	},
	RCDuplicate: {
		Description: "duplicate transmission",
		CanRetry:    false,
	},
}
