package api

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

const (
	maxBlobFile = 100 << 20 // bytes of a file loaded into a BLOB
	maxImage    = 20 << 20  // bytes of a BLOB shown as a picture
)

var (
	errBlobFileTooBig = fmt.Errorf("файл больше %d МБ, в BLOB он не загружен", maxBlobFile>>20)
	errUnknownFile    = errors.New("файл для BLOB не выбран в этом подключении")
)

// PickedFile is a file the user chose for a BLOB. The file is read when the
// row is saved; Token names it in FileValue.
type PickedFile struct {
	Token string `json:"token"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
}

// FileValue sets a binary BLOB column to the contents of a picked file.
type FileValue struct {
	Column string `json:"column"`
	Token  string `json:"token"`

	data []byte
}

// PickBlobFile asks for a file to put into a BLOB; nil when the user cancels.
func (a *App) PickBlobFile(connID string) (*PickedFile, error) {
	s, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	path, err := a.ui.OpenFile("Загрузить в BLOB", "*.*")
	if err != nil || path == "" {
		return nil, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("load blob: %w", err)
	}
	if st.Size() > maxBlobFile {
		return nil, errBlobFileTooBig
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.picked == nil {
		s.picked = map[string]string{}
	}
	token := "f" + strconv.Itoa(len(s.picked)+1)
	s.picked[token] = path
	return &PickedFile{Token: token, Name: filepath.Base(path), Size: st.Size()}, nil
}

// readPicked returns the edit with the contents of its files.
func (s *session) readPicked(e RowEdit) (RowEdit, error) {
	e.Files = slices.Clone(e.Files)
	for i, f := range e.Files {
		s.mu.Lock()
		path, ok := s.picked[f.Token]
		s.mu.Unlock()
		if !ok {
			return e, fmt.Errorf("%s: %w", f.Column, errUnknownFile)
		}
		data, err := os.ReadFile(path) //nolint:gosec // the file the user chose
		if err != nil {
			return e, fmt.Errorf("%s: %w", f.Column, err)
		}
		if len(data) > maxBlobFile { // it has grown since
			return e, fmt.Errorf("%s: %w", f.Column, errBlobFileTooBig)
		}
		e.Files[i].data = data
	}
	return e, nil
}

// OpenTextFile asks for a text file, to put into a text BLOB, and reads it as
// a script is read; nil when the user cancels.
func (a *App) OpenTextFile() (*ScriptFile, error) {
	path, err := a.ui.OpenFile("Загрузить текст", "*.*")
	if err != nil || path == "" {
		return nil, err
	}
	return readScript(path)
}

// SaveTextFile asks for a file and writes a text to it in UTF-8. It returns
// the path, "" if the user cancelled.
func (a *App) SaveTextFile(text string) (string, error) {
	path, err := a.ui.SaveFile("Сохранить текст", "text.txt", "*.*")
	if err != nil || path == "" {
		return "", err
	}
	if err := replaceUserFile(path, []byte(text), 0o600); err != nil {
		return "", fmt.Errorf("save text: %w", err)
	}
	return path, nil
}

// BlobImage returns a BLOB cell of the last result as a data URL when it is
// a picture that a browser shows, else "".
func (a *App) BlobImage(connID, docID string, row, col int) (_ string, err error) {
	sp := a.op("sql.blobImage", connID)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.session(connID)
	if err != nil {
		return "", err
	}
	d, tab := s.doc(docID)
	v, err := blobOf(d, tab, row, col)
	if err != nil {
		return "", err
	}
	data, ok := v.([]byte)
	if !ok {
		return "", nil
	}
	return imageURL(data), nil
}

// imageURL knows the pictures by their first bytes. SVG is not among them: it
// is a document that may ask for others.
func imageURL(data []byte) string {
	if len(data) > maxImage {
		return ""
	}
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/bmp", "image/webp":
		return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	default:
		return ""
	}
}
