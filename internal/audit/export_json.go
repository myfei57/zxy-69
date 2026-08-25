package audit

import "encoding/json"

func (r *Recorder) JSON() ([]byte, error) {
	return json.Marshal(r.events)
}
