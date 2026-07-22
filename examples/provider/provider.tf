# Using noauth (default)
provider "ironic" {
  url          = "http://localhost:6385/v1"
  microversion = "1.99"
  timeout      = 900
}

# Using http_basic authentication
# provider "ironic" {
#   url            = "http://localhost:6385/v1"
#   microversion   = "1.99"
#   auth_strategy  = "http_basic"
#   ironic_username = "admin"
#   ironic_password = "password"
# }

# Using keystone authentication with clouds.yaml
# provider "ironic" {
#   auth_strategy = "keystone"
#   cloud         = "mycloud"
#   microversion  = "1.99"
# }

# Using keystone authentication with environment variables
# (set OS_AUTH_URL, OS_USERNAME, OS_PASSWORD, etc.)
# provider "ironic" {
#   auth_strategy = "keystone"
#   microversion  = "1.99"
# }

# Using keystone with explicit endpoint override
# provider "ironic" {
#   auth_strategy = "keystone"
#   cloud         = "mycloud"
#   url           = "https://ironic.example.com:6385/v1"
#   microversion  = "1.99"
# }
