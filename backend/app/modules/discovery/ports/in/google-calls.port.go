package in

import "context"

// GooglePurpose says why a Google call is made, for the admin's usage page.
type GooglePurpose string

const (
	PurposeLookup    GooglePurpose = "lookup"    // a traveller's homepage search
	PurposePhoto     GooglePurpose = "photo"     // a place photo shown
	PurposeRequested GooglePurpose = "requested" // places of a destination prepared on request (or refreshed on use)
	PurposeGeometry  GooglePurpose = "geometry"  // coordinates of a requested destination, before they expire
	PurposeDiscovery GooglePurpose = "discovery" // scheduled place discovery of the curated destinations
	PurposeSync      GooglePurpose = "sync"      // place details before they expire
	PurposeImport    GooglePurpose = "import"    // curated CSV import
	PurposeStays     GooglePurpose = "stays"
	PurposeProviders GooglePurpose = "providers" // rental shops
	PurposeOther     GooglePurpose = "other"
)

type (
	purposeKey    struct{}
	googleUserKey struct{}
)

// WithGooglePurpose labels the Google calls made with ctx.
func WithGooglePurpose(ctx context.Context, p GooglePurpose) context.Context {
	return context.WithValue(ctx, purposeKey{}, p)
}

func GooglePurposeOf(ctx context.Context) GooglePurpose {
	if p, ok := ctx.Value(purposeKey{}).(GooglePurpose); ok {
		return p
	}
	return PurposeOther
}

// WithGoogleUser attributes the Google calls made with ctx to a signed-in user.
func WithGoogleUser(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, googleUserKey{}, userID)
}

func GoogleUserOf(ctx context.Context) string {
	id, _ := ctx.Value(googleUserKey{}).(string)
	return id
}
