# ListIpdReviewFormsByIssueId

根据工作项ID查询关联的评审单列表。支持查询的评审单类型包括：变更评审、通用评审、基线评审。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/process-instances/query/{{issue_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
```

## 请求示例

```bash
hcloud ProjectMan ListIpdReviewFormsByIssueId --cli-profile=profileName --project_id=value --issue_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    返回状态。
  message
    string    请求信息。
  result.total
    integer    总数。
  result.process_instances.[N].cc
    string    抄送人，多值使用英文逗号分隔。
  result.process_instances.[N].approver
    string    评审单决策人。
  result.process_instances.[N].closed_time
    string    评审单完成时间。
  result.process_instances.[N].reviewer
    string    评审专家。
  result.process_instances.[N].type
    string    评审分类。
  result.process_instances.[N].title
    string    标题。
  result.process_instances.[N].modified_date
    string    修改时间。
  result.process_instances.[N].created_by.user_id
    string    用户ID。
  result.process_instances.[N].created_by.user_num_id
    integer    用户短ID。
  result.process_instances.[N].created_by.user_name
    string    用户名称。
  result.process_instances.[N].created_by.domain_id
    string    用户所属域ID。
  result.process_instances.[N].created_by.domain_name
    string    租户名称。
  result.process_instances.[N].created_by.nick_name
    string    用户昵称。
  result.process_instances.[N].created_by.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.process_instances.[N].created_by.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.process_instances.[N].created_by.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.process_instances.[N].domain_id
    string    项目空间ID。
  result.process_instances.[N].number
    string    评审编号。
  result.process_instances.[N].need_approval
    string    是否需要决策人审批。
  result.process_instances.[N].modified_by.user_id
    string    用户ID。
  result.process_instances.[N].modified_by.user_num_id
    integer    用户短ID。
  result.process_instances.[N].modified_by.user_name
    string    用户名称。
  result.process_instances.[N].modified_by.domain_id
    string    用户所属域ID。
  result.process_instances.[N].modified_by.domain_name
    string    租户名称。
  result.process_instances.[N].modified_by.nick_name
    string    用户昵称。
  result.process_instances.[N].modified_by.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.process_instances.[N].modified_by.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.process_instances.[N].modified_by.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.process_instances.[N].approval_time
    string    审批时间。
  result.process_instances.[N].plan_end_date
    string    计划结束时间。
  result.process_instances.[N].id
    string    评审单ID。
  result.process_instances.[N].state
    string    评审单数据状态。
  result.process_instances.[N].created_date
    string    创建时间。
  result.process_instances.[N].category
    string    评审单类型。
  result.process_instances.[N].plan_start_date
    string    计划开始时间。
  result.process_instances.[N].status.code
    string    状态编码。
  result.process_instances.[N].status.name
    string    状态名称。
  result.process_instances.[N].ccbs.[N].watcher
    string    是否关注。
  result.process_instances.[N].ccbs.[N].user_id
    string    用户ID。
  result.process_instances.[N].ccbs.[N].user_num_id
    string    用户数字ID。
  result.process_instances.[N].ccbs.[N].user_name
    string    用户名称。
  result.process_instances.[N].ccbs.[N].domain_id
    string    租户ID。
  result.process_instances.[N].ccbs.[N].domain_name
    string    租户名称。
  result.process_instances.[N].ccbs.[N].nick_name
    string    昵称。
  result.process_instances.[N].ccbs.[N].role_id
    string    角色ID。
  result.process_instances.[N].ccbs.[N].role_name
    string    角色名称。
  result.process_instances.[N].ccbs.[N].image_id
    string    用户头像。
  result.process_instances.[N].ccbs.[N].region
    string    区域。
  result.process_instances.[N].ccbs.[N].opinion
    string    意见。
  result.process_instances.[N].ccbs.[N].description
    string    描述。
  result.process_instances.[N].ccbs.[N].owner
    string    责任人。
  result.process_instances.[N].ccbs.[N].ccbId
    string    决策人ID。
  result.process_instances.[N].ccbs.[N].has_removed
    string    是否已移出项目。
  result.process_instances.[N].opinions.[N].id
    string    opinion主键。
  result.process_instances.[N].opinions.[N].type
    string    类型分类。
  result.process_instances.[N].opinions.[N].state
    string    数据状态。
  result.process_instances.[N].opinions.[N].status
    string    opinion状态。
  result.process_instances.[N].opinions.[N].region
    string    区域。
  result.process_instances.[N].opinions.[N].category
    string    类型。
  result.process_instances.[N].opinions.[N].title
    string    标题。
  result.process_instances.[N].opinions.[N].rounds
    string    评审轮次。
  result.process_instances.[N].opinions.[N].opinion
    string    评审意见。
  result.process_instances.[N].opinions.[N].description
    string    描述。
  result.process_instances.[N].opinions.[N].modified_by
    string    修改人。
  result.process_instances.[N].opinions.[N].modified_date
    string    修改时间。
  result.process_instances.[N].opinions.[N].created_by.watcher
    string    是否关注。
  result.process_instances.[N].opinions.[N].created_by.user_id
    string    用户ID。
  result.process_instances.[N].opinions.[N].created_by.user_num_id
    string    用户数字ID。
  result.process_instances.[N].opinions.[N].created_by.user_name
    string    用户名称。
  result.process_instances.[N].opinions.[N].created_by.domain_id
    string    租户ID。
  result.process_instances.[N].opinions.[N].created_by.domain_name
    string    租户名称。
  result.process_instances.[N].opinions.[N].created_by.nick_name
    string    昵称。
  result.process_instances.[N].opinions.[N].created_by.role_id
    string    角色ID。
  result.process_instances.[N].opinions.[N].created_by.role_name
    string    角色名称。
  result.process_instances.[N].opinions.[N].created_by.image_id
    string    用户头像。
  result.process_instances.[N].opinions.[N].created_by.region
    string    区域。
  result.process_instances.[N].opinions.[N].created_by.opinion
    string    意见。
  result.process_instances.[N].opinions.[N].created_by.description
    string    描述。
  result.process_instances.[N].opinions.[N].created_by.owner
    string    责任人。
  result.process_instances.[N].opinions.[N].created_by.ccbId
    string    决策人ID。
  result.process_instances.[N].opinions.[N].created_by.has_removed
    string    是否已移出项目。
  result.process_instances.[N].opinions.[N].created_date
    string    创建时间。
  result.process_instances.[N].opinions.[N].tenant_id
    string    租户ID。
  result.process_instances.[N].opinions.[N].domain_id
    string    项目空间ID。
  result.process_instances.[N].opinions.[N].issue_category
    string    对象类型。
  result.process_instances.[N].opinions.[N].issue_id
    string    对象ID。
  result.process_instances.[N].opinions.[N].curr_owner.watcher
    string    是否关注。
  result.process_instances.[N].opinions.[N].curr_owner.user_id
    string    用户ID。
  result.process_instances.[N].opinions.[N].curr_owner.user_num_id
    string    用户数字ID。
  result.process_instances.[N].opinions.[N].curr_owner.user_name
    string    用户名称。
  result.process_instances.[N].opinions.[N].curr_owner.domain_id
    string    租户ID。
  result.process_instances.[N].opinions.[N].curr_owner.domain_name
    string    租户名称。
  result.process_instances.[N].opinions.[N].curr_owner.nick_name
    string    昵称。
  result.process_instances.[N].opinions.[N].curr_owner.role_id
    string    角色ID。
  result.process_instances.[N].opinions.[N].curr_owner.role_name
    string    角色名称。
  result.process_instances.[N].opinions.[N].curr_owner.image_id
    string    用户头像。
  result.process_instances.[N].opinions.[N].curr_owner.region
    string    区域。
  result.process_instances.[N].opinions.[N].curr_owner.opinion
    string    意见。
  result.process_instances.[N].opinions.[N].curr_owner.description
    string    描述。
  result.process_instances.[N].opinions.[N].curr_owner.owner
    string    责任人。
  result.process_instances.[N].opinions.[N].curr_owner.ccbId
    string    决策人ID。
  result.process_instances.[N].opinions.[N].curr_owner.has_removed
    string    是否已移出项目。
  result.process_instances.[N].opinions.[N].co_id
    string    变更对象ID。
  result.process_instances.[N].opinions.[N].user_id
    string    用户ID。
  result.process_instances.[N].opinions.[N].opinion_issue_id
    string    评审工作项ID。
  result.process_instances.[N].opinions.[N].opinion_issue_category
    string    评审工作项类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "",
  "result": {
    "process_instances": [
      {
        "approver": "c533da3e53244b589e7175bb766859ac",
        "category": "GR",
        "ccbs": [
          {
            "domain_id": "4e919d73499648e3b0292cd3cbef806a",
            "nick_name": "xiaoxionghui昵称",
            "role_id": "64a130fe0a4b4bb4921768a5b327a30a",
            "role_name": "项目经理",
            "user_id": "c533da3e53244b589e7175bb766859ac",
            "user_name": "xiaoxionghui001"
          }
        ],
        "cr2co": "",
        "created_by": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "nick_name": "fortest1-devuc",
          "role_id": "64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b",
          "role_name": "项目经理,项目管理员",
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01"
        },
        "created_date": "1773633182962",
        "description": "\u003cp\u003e\u003cstrong\u003e【通用评审背景】\u003c/strong\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e\u003cstrong\u003e【通用评审价值】\u003c/strong\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e\u003cstrong\u003e【通用评审详情】\u003c/strong\u003e\u003c/p\u003e\u003cbr\u003e",
        "domain_id": {
          "category": "Project",
          "category_template_id": "10001",
          "created_by": "a360371833bf4c558f796fd707b44daf",
          "feature_template_id": "10001",
          "id": "1145370089831313408",
          "model_id": "10001",
          "modified_by": "a360371833bf4c558f796fd707b44daf",
          "project_id": "de7115f62a96485b8ceaac6e68c701c4",
          "project_template_id": "10001",
          "state": "正在工作",
          "tenant_id": "4e919d73499648e3b0292cd3cbef806a",
          "title": "IPD-bugfix-M1-0627追溯图谱"
        },
        "handing_cos": "",
        "id": "1240270720865181697",
        "modified_by": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "nick_name": "fortest1-devuc",
          "role_id": "64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b",
          "role_name": "项目经理,项目管理员",
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01"
        },
        "modified_date": "1773633182962",
        "need_approval": "yes",
        "number": "GR20260316368608",
        "state": "正在工作",
        "status": {
          "code": "ToBeApproved",
          "name": "待决策"
        },
        "title": "GR-验证IR关联三种评审单",
        "type": "process_instance"
      },
      {
        "approval_time": "1773633151000",
        "category": "CR",
        "ccb_description": "ok",
        "ccbs": [
          {
            "domain_id": "4e919d73499648e3b0292cd3cbef806a",
            "nick_name": "xiaoxionghui昵称",
            "role_id": "64a130fe0a4b4bb4921768a5b327a30a",
            "role_name": "项目经理",
            "user_id": "c533da3e53244b589e7175bb766859ac",
            "user_name": "xiaoxionghui001"
          }
        ],
        "closed_time": "1773633151806",
        "cos": [
          {
            "__placeholder_flag": false,
            "after_change": "{\"view\":{\"plan_pi\":{\"id\":\"1145370903077498880\",\"type\":\"plan\",\"title\":\"R111\",\"category\":\"PI\",\"description\":\"换个修改方式\",\"state\":\"正在工作\",\"status\":{\"display_value\":\"进行中\",\"code\":\"going\"},\"children\":[{\"id\":\"1145372554479521793\",\"type\":\"plan\",\"title\":\"S11\",\"category\":\"Iteration\",\"state\":\"正在工作\",\"status\":{\"display_value\":\"进行中\",\"code\":\"going\"},\"origin_id\":\"1145372554479521793\",\"domain_id\":\"1145370089831313408\",\"display_value\":\"S11\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"modified_by\":\"a360371833bf4c558f796fd707b44daf\",\"owner\":\"a360371833bf4c558f796fd707b44daf\",\"modified_date\":\"1768811839251\",\"plan_start_date\":\"1750953600000\",\"plan_end_date\":\"1751644799999\",\"created_date\":\"1751007696000\",\"parent_id\":\"1145370903077498880\",\"downstream_plans\":[],\"domain\":{\"id\":\"1145370089831313408\",\"name\":\"IPD-bugfix-M1-0627追溯图谱\",\"title\":\"IPD-bugfix-M1-0627追溯图谱\",\"project_id\":\"de7115f62a96485b8ceaac6e68c701c4\",\"parent_id\":null,\"category\":\"Project\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"model_id\":\"10001\",\"children\":[],\"project_template_id\":\"10001\",\"category_template_id\":\"10001\",\"category_template_name\":null,\"feature_template_id\":\"10001\",\"feature_template_name\":null,\"is_managed_by_tenant\":false,\"is_locked\":false},\"collaboration_count\":0},{\"id\":\"1190972733488144385\",\"type\":\"plan\",\"title\":\"S-已基线\",\"category\":\"Iteration\",\"state\":\"正在工作\",\"status\":{\"display_value\":\"进行中\",\"code\":\"going\"},\"origin_id\":\"1190972733488144385\",\"domain_id\":\"1145370089831313408\",\"display_value\":\"S-已基线\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"modified_by\":\"a360371833bf4c558f796fd707b44daf\",\"owner\":\"a360371833bf4c558f796fd707b44daf\",\"modified_date\":\"1761897680953\",\"plan_start_date\":\"1750953600000\",\"plan_end_date\":\"1752249599999\",\"created_date\":\"1761879626862\",\"parent_id\":\"1145370903077498880\",\"baseline\":\"baselined\",\"downstream_plans\":[],\"domain\":{\"id\":\"1145370089831313408\",\"name\":\"IPD-bugfix-M1-0627追溯图谱\",\"title\":\"IPD-bugfix-M1-0627追溯图谱\",\"project_id\":\"de7115f62a96485b8ceaac6e68c701c4\",\"parent_id\":null,\"category\":\"Project\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"model_id\":\"10001\",\"children\":[],\"project_template_id\":\"10001\",\"category_template_id\":\"10001\",\"category_template_name\":null,\"feature_template_id\":\"10001\",\"feature_template_name\":null,\"is_managed_by_tenant\":false,\"is_locked\":false},\"collaboration_count\":0}],\"origin_id\":\"1145370903077498880\",\"domain_id\":\"1145370089831313408\",\"display_value\":\"R111\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"modified_by\":\"a360371833bf4c558f796fd707b44daf\",\"owner\":\"a360371833bf4c558f796fd707b44daf\",\"modified_date\":\"1773458839243\",\"plan_start_date\":\"1750953600000\",\"plan_end_date\":\"1752249599999\",\"created_date\":\"1751007303000\",\"baseline\":\"baselined\",\"downstream_plans\":[],\"domain\":{\"id\":\"1145370089831313408\",\"name\":\"IPD-bugfix-M1-0627追溯图谱\",\"title\":\"IPD-bugfix-M1-0627追溯图谱\",\"project_id\":\"de7115f62a96485b8ceaac6e68c701c4\",\"parent_id\":null,\"category\":\"Project\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"model_id\":\"10001\",\"children\":[],\"project_template_id\":\"10001\",\"category_template_id\":\"10001\",\"category_template_name\":null,\"feature_template_id\":\"10001\",\"feature_template_name\":null,\"is_managed_by_tenant\":false,\"is_locked\":false},\"collaboration_count\":0}},\"execute\":{\"plan_pi\":\"1145370903077498880\"},\"snapshot\":{\"develop_owner\":null,\"parent_status\":\"no\",\"type\":\"requirement\",\"plan_test_end_date\":null,\"number\":\"IR20260316368700\",\"convolution_actual_hours\":null,\"path\":\"/1240258003525734400\",\"workload_man_day\":null,\"children\":null,\"c7395285812113928192\":null,\"id\":\"1240258003525734400\",\"state\":\"正在工作\",\"need_break\":{\"id\":\"1145370090383777806\",\"field_id\":\"10164\",\"display_value\":\"是\",\"value\":\"yes\",\"code\":\"yes\",\"value_py\":\"yes\",\"sequence\":1.0,\"level\":1,\"domain_id\":\"1145370089831313408\",\"belong_definition_type\":\"5\"},\"collaborative_history\":null,\"c7413076264967385088\":null,\"c7323444293265399808\":null,\"baseline\":{\"id\":\"1145370090379583505\",\"field_id\":\"10106\",\"display_value\":\"已基线\",\"value\":\"baselined\",\"code\":\"baselined\",\"value_py\":\"baselined\",\"sequence\":2.0,\"level\":1,\"domain_id\":\"1145370089831313408\",\"belong_definition_type\":\"5\"},\"priority\":null,\"break_status\":{\"id\":\"1145370090379583513\",\"field_id\":\"10253\",\"display_value\":\"未分解\",\"value\":\"undecomposed\",\"code\":\"undecomposed\",\"value_py\":\"undecomposed\",\"sequence\":2.0,\"level\":1,\"domain_id\":\"1145370089831313408\",\"belong_definition_type\":\"5\"},\"assignee\":{\"user_id\":\"a360371833bf4c558f796fd707b44daf\",\"user_name\":\"devcloud_devcloud_xxx_01\",\"domain_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"nick_name\":\"fortest1-devuc\",\"role_id\":\"64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b\",\"role_name\":\"项目经理,项目管理员\",\"role_alias_name\":\"Project manager,Project admin\",\"role_code\":\"Project manager,project_admin\"},\"inherit_button\":\"hide\",\"status\":{\"id\":\"1145370090404749335\",\"belonging\":\"START\",\"space_id\":\"1145370089831313408\",\"name\":\"初始\",\"code\":\"Start\",\"definition_type\":\"5\",\"belong_definition_type\":3,\"display_value\":\"初始\",\"position\":1,\"displayable\":1,\"editable\":1,\"deletable\":1,\"mutable\":1,\"title_py\":\"cs\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"created_date\":\"1751007109499\",\"modified_date\":\"1751007109499\",\"modified_by\":\"a360371833bf4c558f796fd707b44daf\",\"linkage_node_fields\":false},\"plan_pi\":null,\"tenant_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"c7256156771560255488\":null,\"c7394937176004878336\":null,\"plan_dev_end_date\":null,\"c7367371615904141312\":null,\"plan_end_date\":null,\"cascade_delete\":\"none\",\"c7397173411921358848\":null,\"issue_opinion_id\":null,\"modified_by\":{\"user_id\":\"c533da3e53244b589e7175bb766859ac\",\"user_name\":\"xiaoxionghui001\",\"domain_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"nick_name\":\"xiaoxionghui昵称\",\"role_id\":\"64a130fe0a4b4bb4921768a5b327a30a\",\"role_name\":\"项目经理\",\"role_alias_name\":\"Project manager\",\"role_code\":\"Project manager\"},\"closed_flag\":null,\"c7405050472057921536\":null,\"collaborative_status\":[],\"position_float\":\"9999999849.9227280000\",\"domain_id\":{\"id\":\"1145370089831313408\",\"name\":\"IPD-bugfix-M1-0627追溯图谱\",\"title\":\"IPD-bugfix-M1-0627追溯图谱\",\"project_id\":\"de7115f62a96485b8ceaac6e68c701c4\",\"parent_id\":\"\",\"category\":\"Project\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"model_id\":\"10001\",\"children\":[],\"project_template_id\":10001,\"category_template_id\":10001,\"category_template_name\":\"\",\"feature_template_id\":10001,\"feature_template_name\":\"\",\"is_managed_by_tenant\":false,\"is_locked\":false},\"c7252057567561654272\":null,\"stay_days\":0,\"ir2feature\":\"\",\"related_network_security\":{\"id\":\"1145370090379583493\",\"field_id\":\"10258\",\"display_value\":\"否\",\"value\":\"no\",\"code\":\"no\",\"value_py\":\"no\",\"sequence\":2.0,\"level\":1,\"domain_id\":\"1145370089831313408\",\"belong_definition_type\":\"5\"},\"assigned_cc\":null,\"workitem2label\":null,\"close_time\":null,\"modified_date\":1773632926361,\"created_by\":{\"user_id\":\"a360371833bf4c558f796fd707b44daf\",\"user_name\":\"devcloud_devcloud_xxx_01\",\"domain_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"nick_name\":\"fortest1-devuc\",\"role_id\":\"64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b\",\"role_name\":\"项目经理,项目管理员\",\"role_alias_name\":\"Project manager,Project admin\",\"role_code\":\"Project manager,project_admin\"},\"status_modified_date\":1773630150993,\"important\":null,\"collaboratives\":null,\"parent_id\":null,\"business_domain\":{\"id\":\"1169667958654611460\",\"field_id\":\"10024\",\"display_value\":\"软件\",\"value\":\"software\",\"code\":\"software\",\"value_py\":\"rj\",\"sequence\":0.0,\"level\":1,\"domain_id\":\"1145370089831313408\",\"belong_definition_type\":\"5\"},\"region\":\"xx-xx-xx\",\"c7413122556540137472\":null,\"link\":\"\",\"is_suspended\":null,\"change_status\":null,\"title\":\"IR-三个评审都有\",\"sum_workload_man_day\":null,\"c7302932287538208768\":null,\"ir2rr\":\"\",\"plan_start_date\":null,\"convolution_plan_hours\":null,\"category_layer_id\":\"10001\",\"no_break_reason\":null,\"submitted_by\":[{\"user_id\":\"a360371833bf4c558f796fd707b44daf\",\"user_name\":\"devcloud_devcloud_xxx_01\",\"domain_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"nick_name\":\"fortest1-devuc\",\"role_id\":\"64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b\",\"role_name\":\"项目经理,项目管理员\",\"role_alias_name\":\"Project manager,Project admin\",\"role_code\":\"Project manager,project_admin\"}],\"test_owner\":null,\"issue_review_id\":null,\"setup\":true,\"c7410596070968356864\":null,\"created_date\":1773630150899,\"category\":\"IR\"}}",
            "approver": [
              "c533da3e53244b589e7175bb766859ac"
            ],
            "before_change": "{\"view\":{\"plan_pi\":null}}",
            "category": "CO",
            "change_type": "ModifyPlan",
            "co2br": "",
            "co2cr": "1240270447941820417",
            "co2gr": "",
            "created_by": "a360371833bf4c558f796fd707b44daf",
            "created_date": "1773633117786",
            "domain_id": "1145370089831313408",
            "id": "1240270447476252673",
            "issue_category": "IR",
            "issue_id": "1240258003525734400",
            "last_round_result": "Approved",
            "modified_by": "c533da3e53244b589e7175bb766859ac",
            "modified_date": "1773633151706",
            "number": "IR20260316368700",
            "region": "xx-xx-xx",
            "reviewer": [],
            "rounds": "1",
            "state": "正在工作",
            "status": "Approved",
            "tenant_id": "4e919d73499648e3b0292cd3cbef806a",
            "title": "IR-三个评审都有",
            "type": "associate_issue"
          }
        ],
        "cr2co": "1240270447476252673",
        "created_by": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "nick_name": "fortest1-devuc",
          "role_id": "64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b",
          "role_name": "项目经理,项目管理员",
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01"
        },
        "created_date": "1773633117894",
        "description": "\u003cp\u003e变更类型：移入/移出已基线发布或迭代\u003c/p\u003e\u003cli class='bullet'\u003e变更字段1：发布\u003c/li\u003e\u003cp\u003e变更前：\u003c/p\u003e\u003cp\u003e变更后：R111\u003c/p\u003e",
        "domain_id": {
          "category": "Project",
          "category_template_id": "10001",
          "created_by": "a360371833bf4c558f796fd707b44daf",
          "feature_template_id": "10001",
          "id": "1145370089831313408",
          "model_id": "10001",
          "modified_by": "a360371833bf4c558f796fd707b44daf",
          "project_id": "de7115f62a96485b8ceaac6e68c701c4",
          "project_template_id": "10001",
          "state": "正在工作",
          "tenant_id": "4e919d73499648e3b0292cd3cbef806a",
          "title": "IPD-bugfix-M1-0627追溯图谱"
        },
        "handing_cos": "1240270447476252673",
        "id": "1240270447941820417",
        "modified_by": {
          "ccbId": "system",
          "user_id": "system",
          "user_name": "系统"
        },
        "modified_date": "1773633151863",
        "need_approval": "yes",
        "number": "CR20260316368607",
        "state": "正在工作",
        "status": {
          "code": "Approved",
          "name": "已通过"
        },
        "title": "【修改变更-初始需求】IR20260316368700\"发布\"的修改-验证IR的三种评审关联",
        "type": "process_instance"
      },
      {
        "approval_time": "1773632926000",
        "approver": "c533da3e53244b589e7175bb766859ac",
        "category": "BR",
        "ccb_description": "ok\n",
        "ccbs": [
          {
            "domain_id": "4e919d73499648e3b0292cd3cbef806a",
            "nick_name": "xiaoxionghui昵称",
            "role_id": "64a130fe0a4b4bb4921768a5b327a30a",
            "role_name": "项目经理",
            "user_id": "c533da3e53244b589e7175bb766859ac",
            "user_name": "xiaoxionghui001"
          }
        ],
        "closed_time": "1773632926000",
        "cr2co": "",
        "created_by": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "nick_name": "fortest1-devuc",
          "role_id": "64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b",
          "role_name": "项目经理,项目管理员",
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01"
        },
        "created_date": "1773630518367",
        "description": "\u003cp\u003e\u003cstrong\u003e【基线评审背景】\u003c/strong\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e\u003cstrong\u003e【基线评审价值】\u003c/strong\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e\u003cstrong\u003e【基线评审详情】\u003c/strong\u003e\u003c/p\u003e\u003cbr\u003e",
        "domain_id": {
          "category": "Project",
          "category_template_id": "10001",
          "created_by": "a360371833bf4c558f796fd707b44daf",
          "feature_template_id": "10001",
          "id": "1145370089831313408",
          "model_id": "10001",
          "modified_by": "a360371833bf4c558f796fd707b44daf",
          "project_id": "de7115f62a96485b8ceaac6e68c701c4",
          "project_template_id": "10001",
          "state": "正在工作",
          "tenant_id": "4e919d73499648e3b0292cd3cbef806a",
          "title": "IPD-bugfix-M1-0627追溯图谱"
        },
        "handing_cos": "",
        "id": "1240259544743710721",
        "modified_by": {
          "ccbId": "system",
          "user_id": "system",
          "user_name": "系统"
        },
        "modified_date": "1773632926412",
        "need_approval": "yes",
        "number": "BR20260316368701",
        "state": "正在工作",
        "status": {
          "code": "Passed",
          "name": "已通过"
        },
        "title": "fortest1-devuc的基线评审-初始需求-验证IR关联三种类型评审单",
        "type": "process_instance"
      }
    ],
    "total": 3
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
