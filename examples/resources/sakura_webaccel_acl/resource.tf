resource "sakura_webaccel_acl" "foobar" {
  site_id = "webaccel-site-id" # e.g. sakura_webaccel.foobar.id
  acl = join("\n", [
    "deny 192.0.2.5/25",
    "deny 198.51.100.0",
    "allow all",
  ])

  # if you want to ensure the ACL is applied after the activation, use depends_on to avoid race conditions
  depends_on = [sakura_webaccel_activation.foobar]
}