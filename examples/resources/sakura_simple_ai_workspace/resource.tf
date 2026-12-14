data "sakura_simple_ai_plan" "foobar" {
  name = "ライト"
}

resource "sakura_simple_ai_workspace" "foobar" {
  name    = "foobar"
  plan_id = data.sakura_simple_ai_plan.foobar.id
}
