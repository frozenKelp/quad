package deploy

// Reload runs daemon-reload in whichever systemd contexts the deploy touched:
// the system manager (via sudo) for system paths, the user manager for $HOME.
func Reload(system, user bool, run Execer) error {
	if system {
		if err := run.Run("sudo", "systemctl", "daemon-reload"); err != nil {
			return err
		}
	}
	if user {
		if err := run.Run("systemctl", "--user", "daemon-reload"); err != nil {
			return err
		}
	}
	return nil
}
