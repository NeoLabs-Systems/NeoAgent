package artifacts

import "context"

// Origin says where an artifact came from: which agent made it, in which run,
// and on which of the user's computers. Each may be empty.
type Origin struct{ AgentID, RunID, Device string }

type originKey struct{}

// WithOrigin marks everything stored under ctx as coming from o.
func WithOrigin(ctx context.Context, o Origin) context.Context {
	return context.WithValue(ctx, originKey{}, o)
}

// OriginFrom is the origin ctx carries, or the zero one.
func OriginFrom(ctx context.Context) Origin {
	o, _ := ctx.Value(originKey{}).(Origin)
	return o
}

// Screens is the series of the screenshots of a run. Without a run they are
// only the live view of a computer, which nobody looks for later.
func Screens(ctx context.Context) (series string, internal bool) {
	if run := OriginFrom(ctx).RunID; run != "" {
		return "screens:" + run, false
	}
	return "", true
}

// Copies is the series of the copies of one file on the computer ctx names.
func Copies(ctx context.Context, path string) string {
	return "file:" + OriginFrom(ctx).Device + ":" + path
}
