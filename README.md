# iso8583

The message pieces a card issuer needs to read ISO 8583, written by hand in Go with only the standard library. ISO 8583 is the format card payments speak: when you tap your card at a POS, this is the message that travels to your bank.

It is the first brick of a bigger build, a **Card Transaction Authoriser, issuer side**. Not a switch. A switch sits in the middle and routes. This one sits at the bank, and it is the one that says yes or no.

Reach Me: sundayprincedev@gmail.com

**Status:** work in progress. The message type, bitmap and response codes are here. The codec, which turns the raw bytes of a full message into something Go can read and back again, is next.

## How a card payment travels

You buy something for ₦5,000 and tap your card. Four parties are involved, with the card scheme (Visa, Mastercard, Verve) in the middle:

| Who | What they do |
|---|---|
| Cardholder | Owns the card and the account |
| Merchant | Wants to be paid |
| Acquirer | The merchant's side. Runs the POS and sends the question |
| Issuer | The cardholder's bank. Answers the question |

```
Cardholder -> Merchant -> Acquirer -> Scheme -> Issuer
                                                  |
Cardholder <- Merchant <- Acquirer <- Scheme <- yes / no
```

1. **The POS builds a question.** Who is the card, how much, in what currency, at which terminal. If you typed a PIN, it leaves the POS already encrypted.
2. **The acquirer sends it to the scheme, and the scheme sends it to the issuer.** They can't check your PIN, and they don't know how much is in your account. So they ask.
3. **The issuer decides.** Is the card real? Is it expired? Is the PIN right? Is there enough money? Only the issuer can answer all of these.
4. **The issuer writes the hold down before it says yes.** Approve first and crash before writing, and you have made a promise you have no record of.
5. **The answer goes back the same way,** carrying a two digit code. `00` is approved.

All of that happens while you are standing at the counter. But **the merchant has not been paid yet.** Your money is only held. It moves later, in clearing and settlement.

### Two ways to take the money

**Dual message.** Ask first, take later. A fuel station holds ₦80,000 because nobody knows the final amount yet. The final bill comes in at ₦62,000, that is what gets charged, and the other ₦18,000 is released. It was never debited, only held. If the final bill never comes, the hold expires and everything is released.

**Single message.** The exact amount is known, and nothing is coming later. An ATM withdrawal is the usual example. No hold, straight to the ledger.

The issuer knows which one it is dealing with from the first four digits of the message.

## What's in here

### Message type (`mti.go`)

Four digits, and each one answers a question:

| Digit | Question | Example: `0421` |
|---|---|---|
| Version | Which edition of the standard? | `0`, the 1987 edition |
| Class | What is it about? | `4`, a reversal |
| Function | Asking, telling or answering? | `2`, an advice |
| Origin | Who sent it, and is it a repeat? | `1`, the acquirer, again |

- Each digit is its own Go type, so a class can't end up where a version belongs.
- **Deny by default.** Four valid digits can still make a message that has no business coming in, so there is a list of the 16 types an issuer accepts here. Anything not on it is refused.
- `RequestResponse` gives the type to answer with. `0100` is answered with `0110`.
- A repeat gets the same type of answer as the original: `0100` and `0101` both get `0110`. The network can lose an answer and make the acquirer ask again, and that must not become a second hold.

### Bitmap (`bitmap.go`)

A message can carry up to 128 fields but usually carries a few. The bitmap is a row of switches that says which ones are present, so the reader knows what to expect.

Fields 2, 3, 4, 7 and 11 switched on (card number, processing code, amount, date and time, trace number):

```
0111 0010 0010 0000 ... 0000
7220000000000000
```

- Two `uint64`s, 64 switches each. Fields 65 to 128 live in the second one.
- Field 1 is not data. It means "a second row follows". Callers can't touch it. It comes on with the first field in the second row and goes off when the last one is cleared.
- `Set`, `Clear`, `Has` and `Fields`, built on `|`, `&^` and `&`.

One wrong switch and the reader takes the wrong bytes for every field after it. That is why this part has the most tests.

### Response codes (`responsecodes.go`)

Every answer carries a code. The useful question for the acquirer is not only "was it a no" but "is it worth asking again".

| Code | Meaning | Retry? |
|---|---|---|
| `00` | Approved | No |
| `05` | Do not honor | No |
| `14` | Invalid card number | No |
| `51` | Insufficient funds | No |
| `54` | Expired card | No |
| `55` | Incorrect PIN | No |
| `61` | Exceeds withdrawal amount limit | No |
| `91` | Issuer or switch inoperative | Yes |
| `94` | Duplicate transmission | No |
| `96` | System malfunction | Yes |

A no about the card or the customer stays a no if you send the same message again. A no because a system was down might not.

## Use it

```go
package main

import (
	"fmt"
	"log"

	"github.com/sundayprincedev/iso8583"
)

func main() {
	mti := &iso8583.MTI{
		Version:  iso8583.Version1987,
		Class:    iso8583.ClassAuthorization,
		Function: iso8583.FunctionRequest,
		Origin:   iso8583.OriginAcquirer,
	}

	reply, err := mti.RequestResponse()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply) // 0110

	var bitmap iso8583.Bitmap
	for _, field := range []iso8583.Field{2, 4, 90} {
		if err := bitmap.Set(field); err != nil {
			log.Fatal(err)
		}
	}

	fields, err := bitmap.Fields()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(fields) // [2 4 90]

	info := iso8583.ResponseCodeToInfo[iso8583.RCInsufficientFunds]
	fmt.Println(info.Description, info.CanRetry) // insufficient funds false
}
```

## Test

```bash
go test -race ./...
```

## Next

- [x] Message type, with request to response
- [x] Bitmap, both rows
- [x] Response codes
- [ ] Codec: read and write full messages
- [ ] Fuzz tests, because a parser that faces the network will be sent garbage
