package sqlc

import (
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

func NewID() string {
	id, err := sf.NextID()
	if err != nil {
		panic(err)
	}
	return strconv.FormatUint(id, 10)
}
