package schema

////////////////////////////////////////////////////////////////////////////////
// GLOBALS

const (
	// SchemaName is the schema of the changes which the manager publishes
	SchemaName = "profile"

	// DeviceTable is the table of the changes of the server's devices. A
	// change's row is the device's name, and its data is the device.
	DeviceTable = "device"

	// ProfileTable is the table of the changes of saved profiles. A change says
	// that the table changed, and not which profile, so list them again.
	ProfileTable = "profile"
)
