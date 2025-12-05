package goenv

import (
	"errors"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
)

func ReadEnvFile() ([]byte, error) {
	file, err := os.Open(".env")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	return data, nil
}


func procEnvData(data string, mapData map[string]string) {
	for line := range strings.SplitSeq(data, "\n") {
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if ok {
			mapData[k] = v
		}
	}
}


func Load(typ reflect.Type, val reflect.Value, vars map[string]string) {
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		fieldVal := val.Field(i)

		if !fieldVal.CanSet() {
			continue
		}

		envKeyFull := field.Tag.Get("env")
		if envKeyFull == "" {
			continue
		}

		envKey, opts, _ := strings.Cut(envKeyFull, ",")
		defVal := ""
		if opts != "" {
			if prefix, val, ok := strings.Cut(opts, ":"); ok && prefix == "default" {
				defVal = val
			}
		}

		envValue, ok := vars[envKey]
		if !ok || envValue == "" {
			envValue = defVal
		}
		if envValue == "" {
			continue
		}

		switch fieldVal.Kind() {
		case reflect.String:
			fieldVal.SetString(envValue)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n, err := strconv.ParseInt(envValue, 10, 64); err == nil {
				fieldVal.SetInt(n)
			}
		case reflect.Bool:
			if b, err := strconv.ParseBool(envValue); err == nil {
				fieldVal.SetBool(b)
			}
		case reflect.Float32, reflect.Float64:
			if f, err := strconv.ParseFloat(envValue, 64); err == nil {
				fieldVal.SetFloat(f)
			}
		}
	}
}


func LoadEnv(S any, dotenv bool) error {
	val := reflect.ValueOf(S)
	typ := reflect.TypeOf(S)

	if typ.Kind() != reflect.Pointer {
		return errors.New("LoadEnv requires a pointer to a struct")
	}

	val = val.Elem()
	typ = typ.Elem()

	if typ.Kind() != reflect.Struct {
		return errors.New("LoadEnv requires a pointer to a struct")
	}

	envData := make(map[string]string, 64)

	if dotenv {
		data, err := ReadEnvFile()
		if err != nil {
			return err
		}
		procEnvData(string(data), envData)
	}

	for _, envVar := range os.Environ() {
		if k, v, ok := strings.Cut(envVar, "="); ok {
			envData[k] = v
		}
	}

	Load(typ, val, envData)
	return nil
}