module github.com/f4ga/sla

go 1.26.2

replace scoriadb => ../ScoriaDB

require (
	github.com/google/uuid v1.6.0
	github.com/spf13/cobra v1.10.2
	scoriadb v0.0.0
)

require (
	github.com/google/btree v1.1.3 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
)

replace github.com/f4ga/scoriadb => ../ScoriaDB
