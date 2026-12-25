data "sakura_networking_suite_seg_service_access_profile" "foobar" {
  # database-suite-mysql profile's name example: "database-suite-UUID"
  name = "database-suite-${provider::sakura::srn_parse(sakura_database_suite_mysql_service.foobar.srn).id}"
}
