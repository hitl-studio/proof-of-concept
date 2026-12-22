package config

import "fmt"

func (c *Component) String(key string) (string, error) {
	value, err := c.get(key)
	if err != nil {
		return "", err
	}

	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("configuration key %q: expected string, got %T", key, value)
	}

	return text, nil
}

func (c *Component) Int(key string) (int, error) {
	value, err := c.get(key)
	if err != nil {
		return 0, err
	}

	number, ok := value.(int)
	if !ok {
		return 0, fmt.Errorf("configuration key %q: expected int, got %T", key, value)
	}

	return number, nil
}

func (c *Component) get(key string) (any, error) {
	value, exists := c.values[key]
	if !exists {
		return nil, fmt.Errorf("configuration key %q is missing", key)
	}

	return value, nil
}
