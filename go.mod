module github.com/Yandex-Practicum/tracker

go 1.24.1

require (
		github.com/stretchr/testify v1.10.0
		spentenergy v0.0.0-00010101000000-000000000000
		personaldata v0.0.0-00010101000000-000000000000
		trainings v0.0.0-00010101000000-000000000000
		daysteps v0.0.0-00010101000000-000000000000
		actioninfo v0.0.0-00010101000000-000000000000
)
require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/stretchr/objx v0.5.2 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	spentenergy v0.0.0-00010101000000-000000000000 // indirect
	personaldata v0.0.0-00010101000000-000000000000 // indirect
	trainings v0.0.0-00010101000000-000000000000 // indirect
	daysteps v0.0.0-00010101000000-000000000000 // indirect
	actioninfo v0.0.0-00010101000000-000000000000 // indirect
)

replace (
	spentenergy => /internal/spentenergy
	personaldata => /internal/personaldata
	trainings => /internal/trainings
	daysteps => /internal/daysteps
	actioninfo => /internal/actioninfo
)