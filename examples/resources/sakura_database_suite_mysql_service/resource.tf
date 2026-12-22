resource "sakura_database_suite_mysql_service" "foobar" {
  name                = "foobar-db"
  engine_version      = "9.7.4"
  instance_type       = "4core_8gb_100gb"
  user                = "db_admin"
  topology            = "single"
  password_wo         = "Foobar-password-123"
  password_wo_version = 1
  zone                = "is1a"
  deletion_protection = false

  maintenance = {
    day_of_week = "mon"
    start_time  = "02:00"
  }

  monitoring_suite = {
    enabled = false
  }

  backup = {
    enabled = false
  }
}
