// Package jumbotest holds test doubles and factories for code that depends on the jumbo package:
// FakeTransport and FakeClock replace the network and the clock of the real client, Harness wires them
// together, and the factory functions build fictional Jumbo payloads as the GraphQL API returns them.
package jumbotest
