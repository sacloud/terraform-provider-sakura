resource "sakura_networking_suite_seg_subnet_association" "foobar" {
  name        = "foobar"
  zone        = "is1a"
  gateway_srn = sakura_networking_suite_seg_gateway.foobar.srn
  subnet_srn  = sakura_networking_suite_subnet.foobar.srn
  address_srn = sakura_networking_suite_address.foobar.srn
}
