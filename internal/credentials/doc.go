// Package credentials is the credential broker: it lets an agent use a secret
// without ever seeing it.
//
// Two axes keep it modular:
//
//   - A Source is a password manager (Bitwarden today). It lists and reads
//     vault entries as one normalized Item; adding a password manager means
//     writing a Source beside its integration and passing it in Config.Sources.
//   - A usage is a place a secret goes: "browser" fills a login form in
//     protected mode, "http" adds authentication to an HTTPS request, "env"
//     puts fields into a command's environment on a computer (cloud VM,
//     Daytona sandbox, paired device), "android" types a login into an app.
//     Each usage owns its policy (origins, request target, computers, app
//     packages), checked when the binding is saved and again on every use.
//
// A binding ties one item of one source to one usage. Every use is written to
// credential_usage_audit, and values handed to a computer are remembered per
// run so the run's later tool results are scrubbed of them (Redact).
//
// Saved logins are the owner's own website logins kept sealed in NeoAgent;
// they fill like browser bindings without a password manager.
//
// The browser runtime, the Android device and the SSRF-safe HTTP executor
// belong to other domains and are reached through the Browsers, Android and
// Requester interfaces.
package credentials
