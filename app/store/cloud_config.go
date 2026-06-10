//go:build windows || darwin

package store

// CloudDisabled always returns false — the cloud kill switch has been removed.
func (s *Store) CloudDisabled() (bool, error) {
	return false, nil
}

// CloudStatus always returns cloud enabled with source "none".
func (s *Store) CloudStatus() (bool, string, error) {
	return false, "none", nil
}

// SetCloudEnabled is a no-op — the cloud kill switch has been removed.
func (s *Store) SetCloudEnabled(_ bool) error {
	return nil
}
