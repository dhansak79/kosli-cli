package bitbucket

import "github.com/kosli-dev/cli/internal/types"

func (c *Config) pullRequestApprovers(participants []map[string]any, version int) ([]any, error) {
	if len(participants) == 0 {
		c.Logger.Debug("no approvers found")
		return nil, nil
	}
	approvers := []any{}
	for _, participant := range participants {
		username := approvedBy(participant)
		if username == "" {
			continue
		}
		approval, err := pullRequestApproval(participant, username, version)
		if err != nil {
			return nil, err
		}
		approvers = append(approvers, approval)
	}
	return approvers, nil
}

func pullRequestApproval(participant map[string]any, username string, version int) (any, error) {
	if version == 1 {
		return username, nil
	}
	return participantReview(participant, username, str(participant, "state"))
}

// approvedBy names who approved in participant p, or gives "" when p is no
// approval. An approval with no identity, as from a deleted account, counts
// as none: approval evidence must name who gave it.
func approvedBy(p map[string]any) string {
	if !boolean(p, "approved") {
		return ""
	}
	return str(obj(p, "user"), "display_name")
}

// bitbucketReviews gives each participant's current decision. A participant
// with no state who has commented is a comment; one who has done neither is
// left out.
func bitbucketReviews(participants []map[string]any) ([]types.PRApprovals, error) {
	reviews := []types.PRApprovals{}
	for _, p := range participants {
		username := str(obj(p, "user"), "display_name")
		state := participantReviewState(p)
		if state == "" {
			continue
		}
		// A change request is kept without a name: dropping it would read as
		// none given.
		if username == "" && state != types.ReviewChangesRequested {
			continue
		}
		review, err := participantReview(p, username, state)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, review)
	}
	return reviews, nil
}

func participantReviewState(participant map[string]any) string {
	switch participant["state"] {
	case "approved":
		return types.ReviewApproved
	case "changes_requested":
		return types.ReviewChangesRequested
	case nil:
		if str(participant, "participated_on") != "" {
			return types.ReviewCommented
		}
	}
	return ""
}

func participantReview(participant map[string]any, username, state string) (types.PRApprovals, error) {
	timestamp, err := parseRFC3339NanoTimestamp(str(participant, "participated_on"), "participated_on")
	if err != nil {
		return types.PRApprovals{}, err
	}
	return types.PRApprovals{
		Username:  username,
		State:     state,
		Timestamp: timestamp,
	}, nil
}
