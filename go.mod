module github.com/ssh2incus/ssh2incus-module-template

go 1.25

// ssh2incus is the host binary this module is compiled into.
// It is not a public Go module, so a replace directive is required for
// local development. Adjust the path to point to your ssh2incus checkout.
//
// When ssh2incus builds the final binary it already has the module in its
// dependency graph; the replace below is only needed for standalone
// development (IDE support, go vet, go test).
require ssh2incus v0.0.0-dev

replace ssh2incus v0.0.0-dev => ../ssh2incus
