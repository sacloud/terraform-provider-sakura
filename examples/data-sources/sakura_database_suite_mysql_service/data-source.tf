data "sakura_database_suite_mysql_service" "foobar" {
  name = "foobar-db"
  zone = "is1a"  # use provider's zone if not specified
}
