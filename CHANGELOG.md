# Changelog

## [0.2.0](https://github.com/understory-io/terraform-provider-shiitake/compare/v0.1.2...v0.2.0) (2026-12-09)


### Features

* **slice:** register the slice's ClickHouse provision when it is declared ([2d878cb](https://github.com/understory-io/terraform-provider-shiitake/commit/2d878cb1a9db953cfd8c35da8e84218ae8193570))
* **slice:** register the slice's ClickHouse provision when it is declared ([f65c1af](https://github.com/understory-io/terraform-provider-shiitake/commit/f65c1af5b5b61eb136b1e5dd5102ac6e244dc58f))
* **slice:** register the slice's trigger and ports when they are declared ([90c3919](https://github.com/understory-io/terraform-provider-shiitake/commit/90c391911872f08a388c35b08c38dc5ab23322e6))


### Bug Fixes

* **deps:** move to Go 1.26.12, grpc 1.83.2 and x/net 0.60.0 to clear govulncheck ([161669d](https://github.com/understory-io/terraform-provider-shiitake/commit/161669d1fe0043dcb481fa6ed725af1af9327028))
* **slice:** declare ports as a set, since the server stores them sorted ([6adac15](https://github.com/understory-io/terraform-provider-shiitake/commit/6adac15d3c4698f0a1c51b2dc22e3c4fcb9023fa))

## [0.1.2](https://github.com/understory-io/terraform-provider-shiitake/compare/v0.1.1...v0.1.2) (2026-08-26)


### Bug Fixes

* **ci:** align the mise Go pin with go.mod (1.25 -&gt; 1.26.6) ([#4](https://github.com/understory-io/terraform-provider-shiitake/issues/4)) ([15966e6](https://github.com/understory-io/terraform-provider-shiitake/commit/15966e64d28855d517ae37ac470f25d9ad067238))
