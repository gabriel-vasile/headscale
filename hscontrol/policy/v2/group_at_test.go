package v2

import (
	"net/netip"
	"testing"

	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestGroupNameWithAt(t *testing.T) {
	const group = "group:eng team@example.com"

	alias, err := parseAlias(group)
	require.NoError(t, err)
	require.Equal(t, new(Group(group)), alias)

	owner, err := parseOwner(group)
	require.NoError(t, err)
	require.Equal(t, new(Group(group)), owner)

	approver, err := parseAutoApprover(group)
	require.NoError(t, err)
	require.Equal(t, new(Group(group)), approver)

	users := types.Users{
		{Model: gorm.Model{ID: 1}, Name: "alice"},
		{Model: gorm.Model{ID: 2}, Name: "bob"},
	}
	alice := node("alice", "100.64.0.1", "fd7a:115c:a1e0::1", users[0])
	bob := node("bob", "100.64.0.2", "fd7a:115c:a1e0::2", users[1])
	alice.ID, bob.ID = 1, 2
	nodes := types.Nodes{alice, bob}

	pol := []byte(`{
		"groups": {"group:eng team@example.com": ["alice@"]},
		"tagOwners": {"tag:web": ["group:eng team@example.com"]},
		"autoApprovers": {"routes": {"10.0.0.0/24": ["group:eng team@example.com"]}},
		"acls": [{"action": "accept", "src": ["group:eng team@example.com"], "dst": ["group:eng team@example.com:22"]}],
	}`)
	pm, err := NewPolicyManager(pol, users, nodes.ViewSlice())
	require.NoError(t, err)

	route := netip.MustParsePrefix("10.0.0.0/24")

	for _, n := range nodes {
		member := n.ID == alice.ID
		require.Equal(t, member, pm.NodeCanHaveTag(n.View(), "tag:web"), n.Hostname)
		require.Equal(t, member, pm.NodeCanApproveRoute(n.View(), route), n.Hostname)
	}

	rules, _ := pm.Filter()
	require.Len(t, rules, 1)
	require.Equal(t, []string{"100.64.0.1", "fd7a:115c:a1e0::1"}, rules[0].SrcIPs)
}
