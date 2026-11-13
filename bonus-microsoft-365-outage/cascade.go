// Package cascade is a toy model of a health-check cascade: servers that
// fail their health checks are restarted, and the restarts bring a wave of
// reconnections that knocks them over again. It is not Microsoft's code;
// Microsoft's post-incident report isn't out yet, and every number is invented.
package cascade

import "math"

const (
	Servers      = 20
	Capacity     = 100.0  // work a server can do per minute
	Demand       = 1700.0 // new requests per minute: 85% of the fleet
	Handshake    = 0.3    // extra work to open a new secure connection
	RestartTicks = 3      // minutes a removed server takes to restart
	TriggerFrom  = 2      // minute four servers drop out...
	TriggerTo    = 5      // ...and the minute they're back
	TriggerLost  = 4
)

// Unlimited means no retry budget.
var Unlimited = math.Inf(1)

type Policy struct {
	Name       string
	MaxOut     int     // most servers health checks may hold out at once
	RetryShare float64 // retries allowed per minute, as a share of new requests
}

type Minute struct {
	T         int
	Available int     // servers up before the health check runs
	InService int     // servers serving after it
	Served    float64 // share of the minute's work that got done
	Waiting   float64 // failed requests waiting to be retried
}

func Run(p Policy, minutes int) []Minute {
	downUntil := make([]int, Servers)
	backlog := 0.0
	var out []Minute
	for t := 0; t < minutes; t++ {
		lost := 0
		if t >= TriggerFrom && t < TriggerTo {
			lost = TriggerLost
		}
		var up []int
		held, back := 0, 0
		for s := 0; s < Servers; s++ {
			switch {
			case downUntil[s] > t:
				held++
			case s >= lost:
				up = append(up, s)
				if (t > 0 && downUntil[s] == t) || (s < TriggerLost && t == TriggerTo) {
					back++ // just came back: its clients all reconnect
				}
			}
		}
		available := len(up)
		retries := min(backlog, p.RetryShare*Demand)
		reconnects := float64(back) * Demand / Servers
		work := Demand + retries*(1+Handshake) + reconnects*Handshake

		// A server pushed past its capacity stops answering its health check.
		if len(up) > 0 && work/float64(len(up)) > Capacity {
			remove := max(0, min(len(up), p.MaxOut-held))
			for _, s := range up[:remove] {
				downUntil[s] = t + RestartTicks
			}
			up = up[remove:]
		}
		done := min(work, float64(len(up))*Capacity)
		failed := (Demand + retries) * (1 - done/work)
		backlog += failed - retries
		out = append(out, Minute{t, available, len(up), done / work, backlog})
	}
	return out
}
