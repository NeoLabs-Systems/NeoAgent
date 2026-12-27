// Package custom lets a person add an integration of their own by uploading a
// zip. The zip holds a manifest (integration.json) that describes an HTTP API:
// how to sign in, which requests are tools for the agent and which ones a task
// can watch. Nothing in it is executed. The server makes the described
// requests itself, only to the hosts the manifest names and only to public
// addresses, and a manifest can read nothing but the values of its own
// connect form and its own token.
//
// docs/custom-integrations.md is the format's reference; starter/ is the
// example people download.
package custom
