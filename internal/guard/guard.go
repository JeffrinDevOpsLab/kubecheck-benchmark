package guard

import (
	"fmt"
	"os"
)

// Failure identifies an operational error at the CLI boundary.
type Failure struct{ Err error }

func Check(err error) {
	if err != nil {
		panic(Failure{err})
	}
}

func Require(ok bool, msg string) {
	if !ok {
		Check(fmt.Errorf("%s", msg))
	}
}

func Save(path, data string) { Check(os.WriteFile(path, []byte(data), 0644)) }
