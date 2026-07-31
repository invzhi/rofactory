package sqlc

import (
	"encoding/json"
	"strconv"

	"github.com/sony/sonyflake"
)

var sf *sonyflake.Sonyflake

func init() {
	var err error
	sf, err = sonyflake.New(sonyflake.Settings{})
	if err != nil {
		panic(err)
	}
}

type ID int64

func NewID() ID {
	id, err := sf.NextID()
	if err != nil {
		panic(err)
	}
	return ID(id)
}

func (id ID) String() string {
	return strconv.FormatInt(int64(id), 10)
}

// MarshalJSON implements the [encoding/json.Marshaler] interface.
func (id ID) MarshalJSON() ([]byte, error) {
	s := id.String()

	b := make([]byte, 0, len(s)+2)
	b = append(b, '"')
	b = append(b, s...)
	b = append(b, '"')

	return b, nil
}

// UnmarshalJSON implements the [encoding/json.Unmarshaler] interface.
func (id *ID) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case `""`, "null":
		return nil
	default:
		var number json.Number
		if err := json.Unmarshal(data, &number); err != nil {
			return err
		}

		n, err := number.Int64()
		if err != nil {
			return err
		}

		*id = ID(n)
		return nil
	}
}
