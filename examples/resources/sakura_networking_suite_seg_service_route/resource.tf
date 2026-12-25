resource "sakura_networking_suite_seg_service_route" "foobar" {
  name        = "foobar"
  gateway_srn = sakura_networking_suite_seg_gateway.foobar.srn
  region      = "is1"
  zone        = "is1a"

  rule = {
    backend = {
      service_access_profile_srn = data.sakura_networking_suite_seg_service_access_profile.foobar.srn
    }
  }
}
