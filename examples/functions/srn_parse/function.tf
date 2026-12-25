# Example usage of the srn_parse function
# Result:
# {
#   "version":  1,
#   "location": "sakura-is1c",
#   "resource": "sakura.networking-suite.subnet",
#   "id":       "123456789012"
# }
provider::sakura::srn_parse("srnv1:sakura-is1c:sakura.networking-suite.subnet:123456789012")

# Actual example: Get ID part from resource's SRN
provider::sakura::srn_parse(sakura_database_suite_mysql_service.foobar.srn).id