package qmp

import "encoding/json"

// Status describes the QEMU virtual machine’s state.
type Status struct {
	Status     string `json:"status"`
	Running    bool   `json:"running"`
	Singlestep bool   `json:"singlestep"`
}

// BlockDevice represents a virtual block device.
type BlockDevice struct {
	Device   string `json:"device"`
	Inserted struct {
		File     string `json:"file"`
		ReadOnly bool   `json:"ro"`
		Drv      string `json:"drv"`
	} `json:"inserted"`
}

// QueryStatus retrieves the current VM status.
func (c *Client) QueryStatus() (*Status, error) {
	resp, err := c.Execute("query-status", nil)
	if err != nil {
		return nil, err
	}

	var s Status
	if b, ok := resp.Return.(map[string]interface{}); ok {
		_ = decodeToStruct(b, &s)
	}
	return &s, nil
}

// QueryBlock returns all block devices.
func (c *Client) QueryBlock() ([]BlockDevice, error) {
	resp, err := c.Execute("query-block", nil)
	if err != nil {
		return nil, err
	}

	var devices []BlockDevice
	if arr, ok := resp.Return.([]interface{}); ok {
		for _, el := range arr {
			if m, ok := el.(map[string]interface{}); ok {
				var dev BlockDevice
				_ = decodeToStruct(m, &dev)
				devices = append(devices, dev)
			}
		}
	}
	return devices, nil
}

// Stop pauses the VM.
func (c *Client) Stop() error {
	_, err := c.Execute("stop", nil)
	return err
}

// Cont resumes the VM.
func (c *Client) Cont() error {
	_, err := c.Execute("cont", nil)
	return err
}

// Shutdown gracefully powers off the VM.
func (c *Client) Shutdown() error {
	_, err := c.Execute("system_powerdown", nil)
	return err
}

// Backup starts a blockdev-backup job.
func (c *Client) Backup(jobID, device, target, syncMode string) error {
	args := map[string]interface{}{
		"job-id": jobID,
		"device": device,
		"target": target,
		"sync":   syncMode,
	}
	_, err := c.Execute("blockdev-backup", args)
	return err
}

// CancelBackup cancels an active job.
func (c *Client) CancelBackup(jobID string) error {
	args := map[string]interface{}{
		"id": jobID,
	}
	_, err := c.Execute("block-job-cancel", args)
	return err
}

// Helper: decode a generic map[string]interface{} into a typed struct.
func decodeToStruct(m map[string]interface{}, out interface{}) error {
	js, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(js, out)
}
