package provider

// liftFailoverServerID maps the nested server object of a failover IP onto the
// server_id attribute. Without it, routing changes made outside Terraform (an
// actual failover) would never show up as drift.
func liftFailoverServerID(obj map[string]any) {
	server, routed := obj["server"]
	if !routed {
		return
	}
	obj["serverId"] = nil
	if details, ok := server.(map[string]any); ok {
		obj["serverId"] = details["id"]
	}
}
