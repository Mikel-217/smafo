package structs

// NOTE: use this struct as a wrapper before deserializing stuff for Proxmox
// I just want to end this. WHY THE FUCK DO YOU DO SOMETHING LIKE THAT?
type ProxmoxWrapper[T any] struct {
	Data []T `json:"data"`
}

// Use this func to end the wrappers life.
// He wants this, trust
func (p *ProxmoxWrapper[T]) EndWrapper() []T {
	return p.Data
}
