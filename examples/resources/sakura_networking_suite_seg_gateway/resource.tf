resource "sakura_networking_suite_seg_gateway" "foobar" {
  name             = "foobar"
  description      = "foobar gateway"
  region           = "is1"
  zone             = "is1a"
  subnet_group_srn = sakura_networking_suite_subnet_group.foobar.srn
  gateway_class    = "private_access_p2p"
}
