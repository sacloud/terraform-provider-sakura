data "sakura_networking_suite_address" "by_srn" {
  srn = "srnv1:sakura-is1c:sakura.networking-suite.address:5678901234"
}

data "sakura_networking_suite_address" "by_ip" {
  ip_address = "10.0.0.10"
  # Need Subnet SRN when searching by ip_address
  subnet_srn = "srnv1:sakura-is1c:sakura.networking-suite.subnet:2345678901"
}
