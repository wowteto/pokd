package pokd

import "encoding/base64"

func encodeBase64(bz []byte) string {
	return base64.StdEncoding.EncodeToString(bz)
}
