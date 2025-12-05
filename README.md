# goenv

Fast, low-allocation environment variable loader for Go. Loads from `.env` files and `os.Environ()` into struct fields using tags.

## Features

- Zero-copy string parsing with `strings.Cut`
- Minimal allocations (4 allocs/op)
- Supports default values
- Type conversion: string, int, bool, float
- No external dependencies

## Installation

```bash
go get github.com/muzzii255/goenv
```

## Usage

Define your config struct with `env` tags:

```go
package main

import (
	"log"
	"github.com/muzzii255/goenv"
)

type Config struct {
	DBHost string `env:"DB_HOST"`
	DBPort int    `env:"DB_PORT,default:5432"`
	Debug  bool   `env:"DEBUG,default:false"`
}

func main() {
	cfg := &Config{}
	if err := goenv.LoadEnv(cfg, true); err != nil {
		log.Fatal(err)
	}
	
	println(cfg.DBHost)
	println(cfg.DBPort)
}
```

### Tag Format

```
env:"ENV_KEY"                          // Required
env:"ENV_KEY,default:value"            // With default
```

### Supported Types

- `string`
- `int`, `int8`, `int16`, `int32`, `int64`
- `float32`, `float64`
- `bool`

## How It Works

1. Reads `.env` file (if `dotenv=true`)
2. Merges `os.Environ()`
3. Populates struct fields via reflection
4. Uses defaults if env var not set

## Performance

````
```
[BenchmarkLoadEnv-16     343040      3537 ns/op      6312 B/op      4 allocs/op
](
goos: linux
goarch: amd64
pkg: goenv/goenv
cpu: AMD Ryzen 7 5800X 8-Core Processor
BenchmarkLoadEnv-16    	  343040	      3537 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  306944	      3550 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  313255	      3566 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  321298	      3534 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  328192	      3539 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  334293	      3563 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  321202	      3574 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  317616	      3569 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  326244	      3575 ns/op	    6312 B/op	       4 allocs/op
BenchmarkLoadEnv-16    	  319891	      3537 ns/op	    6312 B/op	       4 allocs/op
PASS
ok  	goenv/goenv	11.875s)
```
````



## License
MIT License – see [`LICENSE`](./LICENSE)
