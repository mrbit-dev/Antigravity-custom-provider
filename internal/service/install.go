package service

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func Install(root, binary string, dry bool) (Descriptor, error) {
	d, err := Generate(binary)
	if err != nil {
		return d, err
	}
	if root != "" {
		d.Path = filepath.Join(root, d.Path)
	}
	if dry {
		return d, nil
	}
	if st, err := os.Lstat(d.Path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return d, fmt.Errorf("refusing symlink service descriptor")
	}
	if err := os.MkdirAll(filepath.Dir(d.Path), 0700); err != nil {
		return d, err
	}
	previous, _ := os.ReadFile(d.Path)
	if info, err := os.Stat(d.Path); err == nil && !ownedDescriptor(previous) {
		return d, fmt.Errorf("refusing to overwrite unowned service descriptor (%s)", info.Name())
	}
	backup := d.Path + ".arg-luna.bak"
	if len(previous) > 0 {
		if _, err := os.Stat(backup); os.IsNotExist(err) {
			if err := writeSecure(backup, previous); err != nil {
				return d, err
			}
		}
	}
	if err := writeAtomic(d.Path, []byte(d.Content)); err != nil {
		return d, err
	}
	written, err := os.ReadFile(d.Path)
	if err != nil || string(written) != d.Content {
		if len(previous) > 0 {
			_ = writeAtomic(d.Path, previous)
		}
		if err == nil {
			err = fmt.Errorf("descriptor verification failed")
		}
		return d, err
	}
	return d, nil
}

func Uninstall(path string, dry bool) error {
	if path == "" {
		return fmt.Errorf("service path required")
	}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to remove symlink service descriptor")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !ownedDescriptor(b) {
		return fmt.Errorf("refusing to remove unowned service file")
	}
	if dry {
		return nil
	}
	return os.Remove(path)
}

func writeSecure(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".arg-luna-service-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(0600); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 5; attempt++ {
		if err = os.Rename(name, path); err == nil {
			return nil
		}
		time.Sleep(time.Duration(attempt+1) * 25 * time.Millisecond)
	}
	return err
}
