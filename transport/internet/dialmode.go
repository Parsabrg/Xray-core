package internet

import (
	"strings"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/transport/internet/decoy"
)

// decoy222Prefix starts the one dialMode this build knows:
// "Decoy222.[strict.][<method>.]<drop>.<name>" sends, before a TLS ClientHello, a decoy
// whose SNI is <name> and that reaches the middlebox but dies before the server; the
// kernel's retransmission then carries the real ClientHello. Linux, Android and Windows, no root;
// see decoy.Parse for the parts.
const decoy222Prefix = "Decoy222."

func parseDialMode(dialMode string) (*decoy.Option, error) {
	if value, ok := strings.CutPrefix(dialMode, decoy222Prefix); ok {
		if opt, ok := decoy.Parse(value); ok && !opt.Embedded() {
			return opt, nil
		}
	}
	return nil, errors.New(`invalid dialMode, want "Decoy222.[strict.][transmitfile.][cut3|cut4.][hello|swap|hex|get|post.][auto|1..255|ipopt|md5.]<domain or hex>": `, dialMode)
}

// CheckDialMode validates a dialMode when the config is read: at dial time its error
// would only be an info line per connection. spoof is true for a valid Decoy222 option.
func CheckDialMode(dialMode string) (spoof bool, err error) {
	if dialMode == "" {
		return false, nil
	}
	if _, err := parseDialMode(dialMode); err != nil {
		return false, err
	}
	return true, nil
}
