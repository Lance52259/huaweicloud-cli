# BatchCreateIssuesV2

批量创建工作项。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/ipdprojectservice/projects/{{project_id}}/issues/batch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].assigned_cc.[N].id
    optional    string    body    用户Id
  --[N].assigned_cc.[N].name
    optional    string    body    用户名称
  --[N].assigned_cc.[N].nick_name
    optional    string    body    用户昵称
  --[N].assignee.id
    optional    string    body    用户Id
  --[N].assignee.name
    optional    string    body    用户名称
  --[N].assignee.nick_name
    optional    string    body    用户昵称
  --[N].business_domain
    optional    string    body    **参数解释**：
    领域字段。
    **约束限制**：
     FE、SF、IR、SR、AR、Bug有此字段。
    **取值范围**：
    - software
    - soft-hardware
    - hardware
    - 性能
    - 功能
    - 运维
    - 运营
    - 用户体验
    - 隐私保护
    - 合规
    - 韧性(可靠性/可用性)
    - 韧性(危险检测与相应恢复)
    - 透明
    - 无害
    - 安全
    - API
    - 成本
    - 可维护性
    - 其他DFX
    - 可用性
    - others
    **默认取值**：
    不涉及。
  --[N].category
    optional    string    body    **参数解释**：
    工作项类型编码。编辑工作项时，此字段必填、值为当前工作项正确的工作项类型，但不会更新此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    支持多种工作项类型，使用英文逗号分隔。
    - 系统设备类项目：RR、SF、IR、SR、AR、Task、Bug
    - 独立软件类项目：RR、SF、IR、US、Task、Bug
    - 云服务类项目：RR、Epic、FE、US、Task、Bug
    **默认取值**：
    不涉及。
  --[N].category_layer_id
    optional    string    body    **参数解释**：
    工作项类型层级关系ID，此参数影响工作项的层级显示。通过[获取模型树配置信息](GetModelConfig.xml)获取，根据参数中的category在响应消息体中category_layer_config中找到对应的category_code，和category_code同级的id就是工作项类型层级关系ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].collaboratives
    optional    string    body    **参数解释**：
    研发需求协同信息，协同任务ID，可通过[查询树状工作项](ShowIpdIssueTree.xml)接口获取，响应消息体中的**collaboratives**字段的值就是研发需求协同信息，协同任务ID。
    **约束限制**：
    协同任务ID。IR、SR、AR、US有此字段。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].custom_fields.[N].code
    optional    string    body    工作项字段code值
  --[N].custom_fields.[N].value
    optional    string    body    工作项自定义字段值，为多选时用英文逗号分隔
  --[N].description
    optional    string    body    **参数解释**：
    工作项描述字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~500000个字符。
    **默认取值**：
    不涉及。
  --[N].feature_set
    optional    string    body    **参数解释**：
    特性集ID。
    **约束限制**：
    仅SF/FE有此字段。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].ir2feature
    optional    string    body    **参数解释**：
    IR和SF的关联字段。
    **约束限制**：
    IR可以填写该字段。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].ir2rr
    optional    string    body    **参数解释**：
    IR关联的RR的Id。
    **约束限制**：
    仅IR有此字段，多选时用英文逗号分隔。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].labels.[N].category_types.[N]
    optional    array<string>    body    标签所属工作项类型编码。
  --[N].labels.[N].color
    optional    string    body    标签颜色RGB。 0~16个字符。
  --[N].labels.[N].id
    optional    string    body    标签ID，可通过查询标签列表接口获取，响应消息体中的id字段的值就是标签ID。
  --[N].labels.[N].label_type
    optional    string    body    标签所属工作项类型，对应工作项的type字段，枚举类型。
  --[N].labels.[N].title
    optional    string    body    标签标题。 1~30个字符。
  --[N].link
    optional    string    body    **参数解释**：
    工作项关联项ID。
    **约束限制**：
    多个关联项用英文逗号分隔，同一工作项最多支持50个关联项。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].parent_id
    optional    string    body    **参数解释**：
    父工作项ID。
    **约束限制**：
    创建子工作项时必填，其他场景非必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].plan_end_date
    optional    string    body    **参数解释**：
    工作项计划结束日期。
    **约束限制**：
    0~13个字符的数字字符串，可选负号前缀。
    **取值范围**：
    时间戳。
    **默认取值**：
    不涉及。
  --[N].plan_pi
    optional    string    body    **参数解释**：
    工作项发布计划ID。
    **约束限制**：
    默认SR、AR、US、Task、Bug有此字段。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].priority
    optional    string    body    **参数解释**：
    工作项优先级。
    **约束限制**：
    RR、SF、FE、IR、SR、AR、Task、Bug可以填写该字段。
    **取值范围**：
    - 低：低优先级。
    - 中：中优先级。
    - 高：高优先级。
    **默认取值**：
    不涉及。
  --[N].recipient.[N].id
    optional    string    body    用户Id
  --[N].recipient.[N].name
    optional    string    body    用户名称
  --[N].recipient.[N].nick_name
    optional    string    body    用户昵称
  --[N].related_network_security
    optional    string    body    **参数解释**：
    是否涉及网络安全。
    **约束限制**：
    仅研发需求有此字段。
    **取值范围**：
    - yes：涉及网络安全。
    - no：不涉及网络安全。
    **默认取值**：
    不涉及。
  --[N].security_level
    optional    string    body    **参数解释**：
    密级。低密级权限者不能访问高密级的工作项。可以通过[[查询字段列表](ListIpdProjectFields.xml)]接口获取，响应消息体中密级的**option**字段的值就是密级字段的可选值。
    **约束限制**：
    仅在涉密环境（SM）下存在此字段，非涉密环境下无此字段。涉密环境下必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].status
    optional    string    body    **参数解释**：
    工作项状态code。可通过[查询工作项状态](ListIssueStatues.xml)接口获取，响应消息体中的**code**字段的值就是工作项状态code。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].submitted_by.[N].id
    optional    string    body    用户Id
  --[N].submitted_by.[N].name
    optional    string    body    用户名称
  --[N].submitted_by.[N].nick_name
    optional    string    body    用户昵称
  --[N].title
    optional    string    body    **参数解释**：
    工作项标题。
    **约束限制**：
     不涉及。
    **取值范围**：
    2~256个字符。
    **默认取值**：
    不涉及。
  --[N].workload
    optional    string    body    **参数解释**：
    工作项计划工时。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~999999999.9中的数字字符串。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan BatchCreateIssuesV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchCreateIssuesV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "assigned_cc": [
      {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      }
    ],
    "assignee": {
      "id": "a360371833bf4c558f796fd707b44daf",
      "name": "这是用户名称",
      "nick_name": "测试昵称"
    },
    "business_domain": "software",
    "category": "RR",
    "category_layer_id": "string",
    "collaboratives": 956489144260796416,
    "custom_fields": [
      {
        "code": "c7073388365101674496",
        "value": 881467547473321987
      }
    ],
    "description": "这是工作项的描述",
    "feature_set": 956584293264568320,
    "ir2feature": 956584293264568320,
    "ir2rr": 956559072707911681,
    "labels": [
      {
        "category_types": [
          {}
        ],
        "color": "#6DDEBB",
        "id": 956308025419804673,
        "label_type": "requirement",
        "title": "红色标签"
      }
    ],
    "link": "881467547473321986,881467547473321987",
    "parent_id": 956239067176935424,
    "plan_end_date": 1719136000000,
    "plan_pi": 956200745322848257,
    "priority": "中",
    "recipient": [
      {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      }
    ],
    "related_network_security": "yes",
    "security_level": 1107549762994176003,
    "status": "Start",
    "submitted_by": [
      {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      }
    ],
    "title": "IR-01",
    "workload": 20
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan BatchCreateIssuesV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].id
    string    需要更新的工作项ID，可通过查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
  result.[N].title
    string    工作项标题，可通过查询树状工作项接口获取，响应消息体中的title字段的值就是工作项标题。
  result.[N].description
    string    工作项描述字段，可通过查询树状工作项接口获取，响应消息体中的description字段的值就是工作项描述字段。
  result.[N].type
    string    工作项大分类定义。工作项创建、编辑无此字段，仅作展示用，可通过查询树状工作项接口获取，响应消息体中的type字段的值就是工作项大分类定义。
  result.[N].number
    string    工作项编号，可通过查询树状工作项接口获取，响应消息体中的number字段的值就是工作项编号。
  result.[N].category
    string    工作项类型，可通过查询树状工作项接口获取，响应消息体中的category字段的值就是工作项类型。
  result.[N].category_layer_id
    string    工作项类型层级关系ID，此参数影响工作项的层级显示。通过获取模型树配置信息获取，根据参数中的category在响应消息体中category_layer_config中找到对应的category_code，和category_code同级的id就是工作项类型层级关系ID。
  result.[N].parent_id
    string    父工作项ID，可通过查询树状工作项接口获取，响应消息体中的parent_id字段的值就是父工作项ID。
  result.[N].project_id
    string    项目的32位uuid，项目唯一标识，通过查询IPD项目列表接口获取，响应消息体中的project_id字段的值就是项目ID。
  result.[N].status
    string    工作项状态code。可通过查询工作项状态接口获取，响应消息体中的code字段的值就是工作项工作项状态code。
  result.[N].state
    string    工作项的生命周期，可选值为“正在工作”，“作废”，可通过查询树状工作项接口获取，响应消息体中的state字段的值就是工作项的生命周期。
  result.[N].assignee.id
    string    用户Id
  result.[N].assignee.name
    string    用户名称
  result.[N].assignee.nick_name
    string    用户昵称
  result.[N].assigned_cc.[N].id
    string    用户Id
  result.[N].assigned_cc.[N].name
    string    用户名称
  result.[N].assigned_cc.[N].nick_name
    string    用户昵称
  result.[N].created_by.id
    string    用户Id
  result.[N].created_by.name
    string    用户名称
  result.[N].created_by.nick_name
    string    用户昵称
  result.[N].created_time
    string    工作项创建时间，unix时间戳，单位：毫秒。
  result.[N].modified_by.id
    string    用户Id
  result.[N].modified_by.name
    string    用户名称
  result.[N].modified_by.nick_name
    string    用户昵称
  result.[N].modified_time
    string    工作项最近更新时间，unix时间戳，单位：毫秒。
  result.[N].plan_end_date
    string    工作项计划结束日期，unix时间戳，单位：毫秒。
  result.[N].close_time
    string    工作项关闭时间，unix时间戳，单位：毫秒。
  result.[N].workload
    string    工作项计划工时。
  result.[N].workload_sum
    string    工作项实际工时。
  result.[N].tenant_id
    string    工作项所属租户ID，可通过查询树状工作项接口获取，响应消息体中的tenant_id字段的值就是工作项所属租户ID。
  result.[N].link
    string    工作项关联项ID。
  result.[N].suspended
    boolean    工作项是否已挂起。
  result.[N].status_modified_time
    string    工作项状态改变时间，可用于计算工作项在当前状态停留天数，unix时间戳，单位：毫秒。
  result.[N].labels.[N].id
    string    标签ID，可通过查询标签列表接口获取，响应消息体中的id字段的值就是标签ID。
  result.[N].labels.[N].category_types.[N]
    array<string>    标签所属工作项类型编码。
  result.[N].labels.[N].label_type
    string    标签所属工作项类型，对应工作项的type字段，枚举类型。
  result.[N].labels.[N].color
    string    标签颜色RGB。 0~16个字符。
  result.[N].labels.[N].title
    string    标签标题。 1~30个字符。
  result.[N].custom_fields.[N].code
    string    工作项字段code值
  result.[N].custom_fields.[N].value
    string    工作项自定义字段值，为多选时用英文逗号分隔
  result.[N].path
    string    子工作项的路径。
  result.[N].ir2feature
    string    IR和SF的关联字段。
  result.[N].need_break
    string    工作项是否需要分解。
  result.[N].break_status
    string    分解状态。
  result.[N].baseline
    string    工作项基线状态。
  result.[N].priority
    string    工作项优先级，部分工作项有此字段。
  result.[N].related_network_security
    string    是否涉及网络安全。
  result.[N].collaboratives
    string    研发需求协同信息，协同任务ID，可通过查询树状工作项接口获取，响应消息体中的collaboratives字段的值就是研发需求协同信息，协同任务ID。
  result.[N].business_domain
    string    领域字段。
  result.[N].plan_pi
    string    工作项发布计划ID。通过发布/迭代计划列表查询接口查询计划列表，返回参数中PlanVO里面的category=PI的对象的id字段就是迭代计划的ID。
  result.[N].plan_iteration
    string    工作项完成的迭代计划ID，在Bug中为修复迭代计划ID。通过发布/迭代计划列表查询接口查询计划列表，返回参数中PlanVO里面的category=Iteration的对象的id字段就是迭代计划的ID。
  result.[N].change_status
    string    工作项变更状态。
  result.[N].no_break_reason
    string    无需分解原因。
  result.[N].submitted_by.[N].id
    string    用户Id
  result.[N].submitted_by.[N].name
    string    用户名称
  result.[N].submitted_by.[N].nick_name
    string    用户昵称
  result.[N].ir2rr
    string    IR关联的RR ID，可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
  result.[N].feature_set
    string    特性集ID，可以通过查询特性集接口获取，响应消息体中的id字段的值就是特性集ID。
  result.[N].expected_repair_date
    string    期望修复时间。预设字段中，仅Bug有此字段，unix时间戳，单位：毫秒。
  result.[N].found_pi
    string    缺陷发现发布计划ID，预设字段中，仅Bug有此字段。通过发布/迭代计划列表查询接口查询计划列表，返回参数中PlanVO里面的category=PI的对象的id字段就是迭代计划的ID。
  result.[N].found_iteration
    string    缺陷发现迭代计划ID，预设字段中，仅Bug有此字段。通过发布/迭代计划列表查询接口查询计划列表，返回参数中PlanVO里面的category=Iteration的对象的id字段就是迭代计划的ID。
  result.[N].reason_analysis
    string    分析原因。
  result.[N].repair_solution
    string    修复方案。预设字段中，仅Bug有此字段。
  result.[N].test_report
    string    测试报告。预设字段中，仅Bug有此字段。
  result.[N].sys_no_repair_reason
    string    无需修复原因。预设字段中，仅Bug有此字段。
  result.[N].sys_activation_reason
    string    激活原因。预设字段中，仅Bug有此字段。
  result.[N].sys_return_reason
    string    退回原因。预设字段中，仅Bug有此字段。
  result.[N].test_failures_times
    integer    回归不通过次数。预设字段中，仅Bug有此字段。
  result.[N].close_type
    string    关闭类型。
  result.[N].plan_owner.id
    string    用户Id
  result.[N].plan_owner.name
    string    用户名称
  result.[N].plan_owner.nick_name
    string    用户昵称
  result.[N].doing_owner.id
    string    用户Id
  result.[N].doing_owner.name
    string    用户名称
  result.[N].doing_owner.nick_name
    string    用户昵称
  result.[N].delivered_owner.id
    string    用户Id
  result.[N].delivered_owner.name
    string    用户名称
  result.[N].delivered_owner.nick_name
    string    用户昵称
  result.[N].checking_owner.id
    string    用户Id
  result.[N].checking_owner.name
    string    用户名称
  result.[N].checking_owner.nick_name
    string    用户昵称
  result.[N].test_owner.id
    string    用户Id
  result.[N].test_owner.name
    string    用户名称
  result.[N].test_owner.nick_name
    string    用户昵称
  result.[N].develop_owner.id
    string    用户Id
  result.[N].develop_owner.name
    string    用户名称
  result.[N].develop_owner.nick_name
    string    用户昵称
  result.[N].processing_owner.id
    string    用户Id
  result.[N].processing_owner.name
    string    用户名称
  result.[N].processing_owner.nick_name
    string    用户昵称
  result.[N].fixed_owner.id
    string    用户Id
  result.[N].fixed_owner.name
    string    用户名称
  result.[N].fixed_owner.nick_name
    string    用户昵称
  result.[N].researchanddevelop_owner.id
    string    用户Id
  result.[N].researchanddevelop_owner.name
    string    用户名称
  result.[N].researchanddevelop_owner.nick_name
    string    用户昵称
  result.[N].analyse_owner.id
    string    用户Id
  result.[N].analyse_owner.name
    string    用户名称
  result.[N].analyse_owner.nick_name
    string    用户昵称
  result.[N].plan_start_date
    string    计划开始时间。工作项的计划启动日期，用于项目进度管理和排期。
  result.[N].expect_delivery_time
    string    期望完成时间。工作项的预期交付日期，用于跟踪工作项是否按期完成。
  result.[N].plan_test_end_date
    string    计划测试结束时间。Bug类型工作项的计划测试完成日期，用于跟踪Bug修复后的测试进度。
  result.[N].severity
    string    严重程度。Bug类型工作项的严重级别，用于评估Bug的影响范围和修复优先级。
  result.[N].promised
    string    是否承诺。RR（原始需求）类型工作项的承诺状态标识，用于标记需求是否已承诺交付。
  result.[N].recipient.[N].id
    string    用户Id
  result.[N].recipient.[N].name
    string    用户名称
  result.[N].recipient.[N].nick_name
    string    用户昵称
  result.[N].sys_no_develop_reason
    string    无需研发原因。RR（原始需求）类型工作项不需要进行研发的原因说明。
  result.[N].val_feature
    string    价值特性。SF/FE类型工作项对应的业务价值特性描述，用于关联业务价值和技术实现。
  result.[N].function_scene
    string    功能场景。SF/FE类型工作项的功能应用场景描述，用于说明特性的使用场景和用户故事。
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：响应成功
    - error：响应失败
  message
    string    **参数解释**：
    操作失败原因。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": [
    {
      "analyse_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "assigned_cc": "[{\"id\":\"a360371833bf4c558f796fd707b44daf\",\"name\":\"devcloud_devcloud_01\",\"nick_name\":\"测试账号\"}]",
      "assignee": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "baseline": "baselined",
      "break_status": "decomposed",
      "business_domain": "software",
      "category": "RR",
      "category_layer_id": "string",
      "change_status": "change-reviewing",
      "checking_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "children": [
        {
          "assigned_cc": "a360371833bf4c558f796fd707b44daf",
          "assignee": "a360371833bf4c558f796fd707b44daf",
          "business_domain": "software",
          "category": "US",
          "children": [],
          "created_by": "a360371833bf4c558f796fd707b44daf",
          "created_time": "1706009399000",
          "custom_fields": [
            {
              "code": "done_ratio",
              "value": "60%"
            },
            {
              "code": "c7148512434669625344",
              "value": "956591616891461635"
            },
            {
              "code": "c7045272255575896064",
              "value": "853351437806120961"
            }
          ],
          "done_ratio": "60%",
          "id": "956636014442356736",
          "link": "",
          "modified_by": "a360371833bf4c558f796fd707b44daf",
          "modified_time": "1706348191000",
          "module": "956584293264568320",
          "number": "US20240123050235",
          "parent_id": "956239067176935424",
          "path": "/956239067176935424/956636014442356736",
          "plan_pi": "956200745322848257",
          "priority": "中",
          "project_id": "8e70d806a8f04d018ea6af6b6ffe7b96",
          "related_network_security": "no",
          "state": "正在工作",
          "status": "Start",
          "status_modified_time": "1706009399000",
          "tenant_id": "4e919d73499648e3b0292cd3cbef806a",
          "title": "US-01",
          "type": "requirement",
          "workload": "20.00"
        }
      ],
      "close_time": 1719136000000,
      "close_type": "问题转需求关闭",
      "collaboratives": 956489144260796416,
      "created_by": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "created_time": 1705914759000,
      "custom_fields": [
        {
          "code": "c7073388365101674496",
          "value": "881467547473321987"
        },
        {
          "code": "done_ratio",
          "value": "50%"
        },
        {
          "code": "c7148512434669625344",
          "value": "956591616891461635"
        },
        {
          "code": "module",
          "value": "956584293264568320"
        },
        {
          "code": "c7148504958125613056",
          "value": "这是项目自定义字段"
        }
      ],
      "delivered_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "description": "这是工作项的描述",
      "develop_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "doing_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "expect_delivery_time": "1717920000000",
      "expected_repair_date": 1732093400000,
      "feature_set": 956584293264568320,
      "fixed_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "found_iteration": 1067820589673181181,
      "found_pi": 1067820589673181185,
      "function_scene": "用户在弱网环境下快速加载页面",
      "id": 956200745322848257,
      "ir2feature": 956584293264568320,
      "ir2rr": 956559072707911681,
      "labels": [
        {
          "category": "Label",
          "color": "#6DDEBB",
          "id": "956308025419804673",
          "label_type": "requirement",
          "modified_by": "a360371833bf4c558f796fd707b44daf",
          "state": "正在工作",
          "title": "IR001",
          "type": "label"
        }
      ],
      "link": "881467547473321986,881467547473321987",
      "modified_by": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "modified_time": 1705914759000,
      "need_break": "yes",
      "no_break_reason": "不需要分解",
      "number": "IR20240122047683",
      "parent_id": 956239067176935424,
      "path": "/956239067176935424/956636014442356736",
      "plan_end_date": 1719136000000,
      "plan_iteration": 1067820589673181185,
      "plan_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "plan_pi": 956200745322848257,
      "plan_start_date": "1716710400000",
      "plan_test_end_date": "1717315200000",
      "priority": "中",
      "processing_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "project_id": "8e70d806a8f04d018ea6af6b6ffe7b96",
      "promised": true,
      "reason_analysis": "代码未合入",
      "recipient": [
        {
          "id": "a360371833bf4c558f796fd707b44daf",
          "name": "这是用户名称",
          "nick_name": "测试昵称"
        }
      ],
      "related_network_security": "yes",
      "repair_solution": "合入代码即可修复",
      "researchanddevelop_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "severity": "严重",
      "state": "正在工作",
      "status": "Start",
      "status_modified_time": 1706172865000,
      "submitted_by": "[{\"id\":\"a360371833bf4c558f796fd707b44daf\",\"name\":\"devcloud_devcloud_01\",\"nick_name\":\"测试账号\"}]",
      "suspended": true,
      "sys_activation_reason": "问题复现",
      "sys_no_develop_reason": "需求暂缓，等待市场反馈",
      "sys_no_repair_reason": "非问题无需修复",
      "sys_return_reason": "问题未修复，需要退回重新修改",
      "tenant_id": "4e919d73499648e3b0292cd3cbef806a",
      "test_failures_times": 1,
      "test_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "test_report": "测试验证通过",
      "title": "IR-01",
      "type": "raw_requirement",
      "val_feature": "提升用户体验的核心功能",
      "workload": 20,
      "workload_sum": 100.5
    }
  ],
  "status": "string"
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
