resource "sakura_networking_suite_address" "specified" {
  subnet_srn = sakura_networking_suite_subnet.foobar.srn
  # Omit ip_address attribute to allocate an available address automatically.
  ip_address = "10.0.0.10"
}

resource "sakura_networking_suite_address" "auto" {
  subnet_srn = sakura_networking_suite_subnet.foobar.srn
  # if you use specified IP address and automatic allocation together, make sure to set depends_on to avoid conflicts.
  depends_on = [sakura_networking_suite_address.specified]
}
