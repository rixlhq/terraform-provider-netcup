package provider

const (
	methodDelete    = "DELETE"
	argSnapshotName = "snapshot_name"
)

const (
	attrDomainID     = "domain_id"
	attrFailoverIPID = "failover_ip_id"
	attrServerID     = "server_id"
	attrUserID       = "user_id"
	attrVlanID       = "vlan_id"
)

// Power states that the SCP API accepts.
const (
	serverStateOn        = "ON"
	serverStateOff       = "OFF"
	serverStateSuspended = "SUSPENDED"
)
