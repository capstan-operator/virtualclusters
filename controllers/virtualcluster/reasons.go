package virtualcluster

const (
	ReasonHostnameTaken     = "HostnameTaken"
	ReasonClusterNotCreated = "ClusterNotCreated"
	ReasonClusterReady      = "ClusterReady"
	ReasonClusterFailed     = "ClusterFailed"
	ReasonAwaitingK3k       = "AwaitingK3k"
	ReasonResizing          = "Resizing"
	ReasonRestoring         = "Restoring"
	ReasonUnrecognisedPhase = "UnrecognisedPhase"
	ReasonClusterTeardown   = "ClusterTeardown"
)
