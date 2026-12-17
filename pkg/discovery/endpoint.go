package discovery

type ServiceEndpoint struct {
	InstanceID string
	Host       string
	Port       int
	Weight     int
	Healthy    bool
	Zone       string
}
