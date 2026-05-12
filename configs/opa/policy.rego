policy.abacus.deny[msg] {
  input.method != "GET"
  input.method != "POST"
  input.method != "PUT"
  input.method != "DELETE"
  msg := "unsupported HTTP method"
}

policy.abacus.deny[msg] {
  not startswith(input.path, "/api/v1/")
  not startswith(input.path, "/health")
  msg := "unauthorized path"
}
