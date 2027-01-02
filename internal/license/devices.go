package license

import (
	"errors"
	"net/http"
)

// Device adalah satu perangkat yang terdaftar di akun.
type Device struct {
	ID       string `json:"device_id"`
	Name     string `json:"name"`
	LastSeen string `json:"last_seen"`
	Platform string `json:"platform"`
}

// DeviceList berisi semua perangkat akun dan ID perangkat ini.
type DeviceList struct {
	This    string   `json:"this"`
	Devices []Device `json:"devices"`
}

// rpc memanggil fungsi database sebagai pengguna yang login. Token yang
// kedaluwarsa diperbarui sekali lewat sync.
func (s *Store) rpc(name string, body, out any) error {
	if s.token == "" {
		return errors.New("Masuk dulu untuk mengatur perangkat")
	}
	if s.access == "" {
		if err := s.sync(); err != nil {
			return err
		}
	}
	err := s.call("/rest/v1/rpc/"+name, body, out)
	var he *httpError
	if errors.As(err, &he) && he.status == http.StatusUnauthorized {
		if err = s.sync(); err == nil {
			err = s.call("/rest/v1/rpc/"+name, body, out)
		}
	}
	return err
}

func (s *Store) Devices() (DeviceList, error) {
	s.op.Lock()
	defer s.op.Unlock()
	list := DeviceList{This: s.device, Devices: []Device{}}
	err := s.rpc("list_devices", struct{}{}, &list.Devices)
	return list, err
}

func (s *Store) RenameDevice(id, name string) error {
	s.op.Lock()
	defer s.op.Unlock()
	return s.rpc("rename_device", map[string]string{"p_id": id, "p_name": name}, nil)
}

// RemoveDevice mengosongkan slot, lalu sync supaya perangkat ini bisa
// langsung mendaftar kalau tadinya penuh.
func (s *Store) RemoveDevice(id string) error {
	s.op.Lock()
	defer s.op.Unlock()
	if id == s.device {
		return errors.New("Perangkat ini tidak bisa dihapus dari sini")
	}
	if err := s.rpc("remove_device", map[string]string{"p_id": id}, nil); err != nil {
		return err
	}
	return s.sync()
}
