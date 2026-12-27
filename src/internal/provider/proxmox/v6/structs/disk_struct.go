package structs

// Disk struct.
// Use this with a get
//
// URL:
// /api2/json/nodes/{nodeId}/disks/list
type ProxmoxDisk struct {
	Serial   string `json:"serial"`
	Size     int    `json:"size"`
	Type     string `json:"type"`
	DevPath  string `json:"devpath"`
	Model    string `json:"model"`
	UsedFor  string `json:"used"`
	Vendor   string `json:"vendor"`
	WearOut  string `json:"wearout"`
	WWN      string `json:"wwn"`
	Mounted  bool   `json:"mounted"`
	Gpt      bool   `json:"gpt"`
	OsDid    int    `json:"osdid"`
	RPM      int    `json:"rpm"`
	ByIdLink string `json:"by_id_link"`
}
