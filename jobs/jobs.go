package jobs

import "app/support/heartbeat"

var All = []any{
	heartbeat.Beat{},
	ConvertUpload{},
}
