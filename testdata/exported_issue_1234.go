package fixture

// Attached is documented.
func Attached() {}

// Detached is separated from its comment.

func Detached() {} // MATCH /remove the blank line between the doc comment and exported function Detached/

/* Block has a detached
comment. */

func Block() {} // MATCH /remove the blank line between the doc comment and exported function Block/

// An unrelated comment.

func Unrelated() {} // MATCH /exported function Unrelated should have comment or be unexported/

func private() {} // Trailing is mentioned in a trailing comment.

func Trailing() {} // MATCH /exported function Trailing should have comment or be unexported/

// Intervening has a declaration between the comment and the function.
var other = 1

func Intervening() {} // MATCH /exported function Intervening should have comment or be unexported/

// DetachedReceiver is documented.
type DetachedReceiver struct{}

// Method has a detached comment.

func (DetachedReceiver) Method() {} // MATCH /remove the blank line between the doc comment and exported method DetachedReceiver.Method/
