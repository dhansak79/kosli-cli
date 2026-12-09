package github

import (
	"context"
	"fmt"
	"slices"

	"github.com/shurcooL/graphql"
)

// signerBatchSize is the most IDs GitHub's nodes(ids:) field accepts.
const signerBatchSize = 100

// signerLogins maps each signed commit's SHA to its signer's login. GitHub
// types signer as User, so a signer that is not one (e.g. a GitHub App)
// comes back null with a field error, which newGraphQLClient drops.
// Unlike the other queries, any error that comes with data is accepted and
// written to debug output: a node asked for by id that comes back null, or
// with a field GitHub could not resolve, only loses its signer.
func (c *GithubConfig) signerLogins(ctx context.Context, query graphqlQueryFunc,
	nodes []graphqlCommitNode) (map[string]string, error) {
	signers := map[string]string{}
	for batch := range slices.Chunk(signedCommitIDs(nodes), signerBatchSize) {
		reply, err := c.querySignerBatch(ctx, query, batch)
		if err != nil {
			return nil, fmt.Errorf("failed to look up commit signers: %w", err)
		}
		reply.recordSigners(signers)
	}
	return signers, nil
}

func signedCommitIDs(nodes []graphqlCommitNode) []graphql.ID {
	ids := []graphql.ID{}
	for _, node := range nodes {
		if node.Commit.Signature != nil {
			ids = append(ids, string(node.Commit.ID))
		}
	}
	return ids
}

type signerQuery struct {
	Nodes []*signerNode `graphql:"nodes(ids: $ids)"`
}

type signerNode struct {
	Commit struct {
		Oid       graphql.String
		Signature *struct {
			Signer *struct {
				Login graphql.String
			}
		}
	} `graphql:"... on Commit"`
}

func (c *GithubConfig) querySignerBatch(ctx context.Context, query graphqlQueryFunc, batch []graphql.ID) (signerQuery, error) {
	var reply signerQuery
	err := c.retry(ctx, func() error {
		reply = signerQuery{}
		err := query(ctx, &reply, map[string]any{"ids": batch})
		if err != nil && len(reply.Nodes) > 0 {
			if debug := c.debugOut(); debug != nil {
				_, _ = fmt.Fprintf(debug, "[debug-github] ignoring error in commit signer lookup: %v\n", err)
			}
			return nil
		}
		return err
	})
	return reply, err
}

func (reply signerQuery) recordSigners(signers map[string]string) {
	for _, node := range reply.Nodes {
		if node == nil {
			continue
		}
		signature := node.Commit.Signature
		if signature != nil && signature.Signer != nil {
			signers[string(node.Commit.Oid)] = string(signature.Signer.Login)
		}
	}
}
