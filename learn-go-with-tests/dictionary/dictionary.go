package dictionary

const (
	ErrNotFound = DictionaryErr("value does not exist")
	ErrExist    = DictionaryErr("value already exist")
)

type DictionaryErr string

func (e DictionaryErr) Error() string {
	return string(e)
}

type Dictionary map[string]string

func (d Dictionary) Search(key string) (string, error) {
	v, ok := d[key]

	if !ok {
		return "", ErrNotFound
	}

	return v, nil
}

func (d Dictionary) Add(key string, value string) error {
	_, err := d.Search(key)

	switch err {
	case ErrNotFound:
		d[key] = value
	case nil:
		return ErrExist
	default:
		return err
	}

	return nil
}

func (d Dictionary) Update(key string, value string) error {
	_, err := d.Search(key)

	switch err {
	case ErrNotFound:
		return err
	case nil:
		d[key] = value
		return nil
	default:
		return err
	}
}
