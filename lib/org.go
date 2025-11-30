package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/go-github/v79/github"
)

// Assuming that we are using org token
func getCurrentOrg(client *github.Client) (*github.Organization, error) {
	orgs, _, err := client.Organizations.List(context.Background(), "", nil)
	if err != nil {
		fmt.Println("Failed to list org repos", err)
		return nil, err
	}

	if len(orgs) == 0 {
		fmt.Println("No orgs found for token!")
		return nil, errors.New("org not found")
	}

	myOrg := orgs[0]
	return myOrg, nil
}
