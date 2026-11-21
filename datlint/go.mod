module github.com/jamesread/greyvar/datlint

go 1.23

replace github.com/jamesread/greyvar/datlib => ../datlib/

replace github.com/jamesread/greyvar/sprite-generator => ../sprite-generator/

require (
	github.com/jamesread/greyvar/datlib v0.0.0
	github.com/jamesread/greyvar/sprite-generator v0.0.0
	github.com/sirupsen/logrus v1.9.3
)

require (
	github.com/yuin/gopher-lua v1.1.2 // indirect
	golang.org/x/sys v0.28.0 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
