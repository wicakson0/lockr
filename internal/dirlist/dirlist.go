package dirlist

type DirList struct {
	RootPath string
	Paths    []string
}

func (d *DirList) SetRootPath(rootpath string) string {
	d.RootPath = rootpath
	return rootpath
}

func (d *DirList) GetRootPath() string {
	return d.RootPath
}

func (d *DirList) AddPath(path string) string {
	if path != "" {
		d.Paths = append(d.Paths, path)
	}
	return path
}

func (d *DirList) PopPath() (string, bool) {
	if len(d.Paths) > 0 {
		path := d.Paths[len(d.Paths)-1]
		d.Paths = d.Paths[:len(d.Paths)-1]

		return path, true
	}
	return "", false
}
