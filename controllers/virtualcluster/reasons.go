package virtualcluster

const (
	ReasonHostnameTaken     = "HostnameTaken"
	ReasonClusterNotCreated = "ClusterNotCreated"
	ReasonClusterReady      = "ClusterReady"
	ReasonClusterFailed     = "ClusterFailed"
	ReasonAwaitingK3k       = "AwaitingK3k"
	ReasonServerNotStarting = "ServerNotStarting"
	ReasonResizing          = "Resizing"
	ReasonRestoring         = "Restoring"
	ReasonUnrecognisedPhase = "UnrecognisedPhase"
	ReasonClusterTeardown   = "ClusterTeardown"
)
