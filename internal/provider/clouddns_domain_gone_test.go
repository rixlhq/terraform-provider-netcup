package provider_test

import (
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// A record of a deleted domain must drop out of state and stay destroyable.
func TestAccCloudDNSRecordOfDeletedDomain(t *testing.T) {
	mock := newCloudDNSMock(t)
	server := httptest.NewServer(mock)
	defer server.Close()
	config := cloudDNSRecordConfig(server.URL, "192.0.2.1")
	gone := mock.set(func(m *cloudDNSMock) { m.domainGone = true })
	// The records vanished with the domain.
	back := mock.set(func(m *cloudDNSMock) { m.domainGone, m.records = false, m.records[:1] })
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config},
		{Config: config, PreConfig: gone, PlanOnly: true, ExpectNonEmptyPlan: true},
		{Config: config, ExpectError: regexp.MustCompile("does not exist")},
		{Config: config, PreConfig: back},
		// Destroy without a preceding refresh must succeed as well.
		{Config: config, PreConfig: gone, Destroy: true},
	}})
}

func TestAccCloudDNSDomainWithoutRevisions(t *testing.T) {
	mock := newCloudDNSMock(t)
	server := httptest.NewServer(mock)
	defer server.Close()
	config := cloudDNSRecordConfig(server.URL, "192.0.2.1")
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config},
		{Config: config, PreConfig: mock.set(func(m *cloudDNSMock) { m.noRevisions = true }), PlanOnly: true, ExpectError: regexp.MustCompile("active DNS revision")},
		{Config: config, PreConfig: mock.set(func(m *cloudDNSMock) { m.noRevisions = false })},
	}})
	mock.assertUnmanaged(t)
}
