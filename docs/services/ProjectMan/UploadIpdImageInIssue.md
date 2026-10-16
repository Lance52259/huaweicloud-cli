# UploadIpdImageInIssue

上传图片并更新到工作项描述中

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/ipdprojectservice/projects/{{project_id}}/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    query    工作项Id
  --file
    required    file    formData    上传的图片内容，当前支持jpg,jpeg,png,gif,bmp,tiff,svg格式的图片
```

## 请求示例

1. 执行 `hcloud ProjectMan UploadIpdImageInIssue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UploadIpdImageInIssue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "issue_id": "value"
  }
}
```

```bash
hcloud ProjectMan UploadIpdImageInIssue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求状态,成功为success，失败时会抛出异常
  message
    string    请求信息，一般情况为空。
  result.id
    string    需要更新的工作项ID，可通过查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
  result.title
    string    工作项标题，可通过查询树状工作项接口获取，响应消息体中的title字段的值就是工作项标题。
  result.description
    string    工作项描述字段，可通过查询树状工作项接口获取，响应消息体中的description字段的值就是工作项描述字段。
  result.type
    string    工作项大分类定义。工作项创建、编辑无此字段，仅作展示用，可通过查询树状工作项接口获取，响应消息体中的type字段的值就是工作项大分类定义。
  result.number
    string    工作项编号，可通过查询树状工作项接口获取，响应消息体中的number字段的值就是工作项编号。
  result.category
    string    工作项类型，可通过查询树状工作项接口获取，响应消息体中的category字段的值就是工作项类型。
  result.category_layer_id
    string    工作项类型层级关系ID，此参数影响工作项的层级显示。通过获取模型树配置信息获取，根据参数中的category在响应消息体中category_layer_config中找到对应的category_code，和category_code同级的id就是工作项类型层级关系ID。
  result.parent_id
    string    父工作项ID，可通过查询树状工作项接口获取，响应消息体中的parent_id字段的值就是父工作项ID。
  result.project_id
    string    项目的32位uuid，项目唯一标识，通过查询IPD项目列表接口获取，响应消息体中的project_id字段的值就是项目ID。
  result.status
    string    工作项状态code。可通过查询工作项状态接口获取，响应消息体中的code字段的值就是工作项工作项状态code。
  result.state
    string    工作项的生命周期，可选值为“正在工作”，“作废”，可通过查询树状工作项接口获取，响应消息体中的state字段的值就是工作项的生命周期。
  result.assignee.id
    string    用户Id
  result.assignee.name
    string    用户名称
  result.assignee.nick_name
    string    用户昵称
  result.assigned_cc.[N].id
    string    用户Id
  result.assigned_cc.[N].name
    string    用户名称
  result.assigned_cc.[N].nick_name
    string    用户昵称
  result.created_by.id
    string    用户Id
  result.created_by.name
    string    用户名称
  result.created_by.nick_name
    string    用户昵称
  result.created_time
    string    工作项创建时间，unix时间戳，单位：毫秒。
  result.modified_by.id
    string    用户Id
  result.modified_by.name
    string    用户名称
  result.modified_by.nick_name
    string    用户昵称
  result.modified_time
    string    工作项最近更新时间，unix时间戳，单位：毫秒。
  result.plan_end_date
    string    工作项计划结束日期，unix时间戳，单位：毫秒。
  result.close_time
    string    工作项关闭时间，unix时间戳，单位：毫秒。
  result.workload
    string    工作项计划工时。
  result.workload_sum
    string    工作项实际工时。
  result.tenant_id
    string    工作项所属租户ID，可通过查询树状工作项接口获取，响应消息体中的tenant_id字段的值就是工作项所属租户ID。
  result.link
    string    工作项关联项ID。
  result.suspended
    boolean    工作项是否已挂起。
  result.status_modified_time
    string    工作项状态改变时间，可用于计算工作项在当前状态停留天数，unix时间戳，单位：毫秒。
  result.labels.[N].id
    string    标签ID，可通过查询标签列表接口获取，响应消息体中的id字段的值就是标签ID。
  result.labels.[N].category_types.[N]
    array<string>    标签所属工作项类型编码。
  result.labels.[N].label_type
    string    标签所属工作项类型，对应工作项的type字段，枚举类型。
  result.labels.[N].color
    string    标签颜色RGB。 0~16个字符。
  result.labels.[N].title
    string    标签标题。 1~30个字符。
  result.custom_fields.[N].code
    string    工作项字段code值
  result.custom_fields.[N].value
    string    工作项自定义字段值，为多选时用英文逗号分隔
  result.path
    string    子工作项的路径。
  result.ir2feature
    string    IR和SF的关联字段。
  result.need_break
    string    工作项是否需要分解。
  result.break_status
    string    分解状态。
  result.baseline
    string    工作项基线状态。
  result.priority
    string    工作项优先级，部分工作项有此字段。
  result.related_network_security
    string    是否涉及网络安全。
  result.collaboratives
    string    研发需求协同信息，协同任务ID，可通过查询树状工作项接口获取，响应消息体中的collaboratives字段的值就是研发需求协同信息，协同任务ID。
  result.business_domain
    string    领域字段。
  result.plan_pi
    string    工作项发布计划ID。通过发布/迭代计划列表查询接口查询计划列表，返回参数中PlanVO里面的category=PI的对象的id字段就是迭代计划的ID。
  result.plan_iteration
    string    工作项完成的迭代计划ID，在Bug中为修复迭代计划ID。通过发布/迭代计划列表查询接口查询计划列表，返回参数中PlanVO里面的category=Iteration的对象的id字段就是迭代计划的ID。
  result.change_status
    string    工作项变更状态。
  result.no_break_reason
    string    无需分解原因。
  result.submitted_by.[N].id
    string    用户Id
  result.submitted_by.[N].name
    string    用户名称
  result.submitted_by.[N].nick_name
    string    用户昵称
  result.ir2rr
    string    IR关联的RR ID，可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
  result.feature_set
    string    特性集ID，可以通过查询特性集接口获取，响应消息体中的id字段的值就是特性集ID。
  result.expected_repair_date
    string    期望修复时间。预设字段中，仅Bug有此字段，unix时间戳，单位：毫秒。
  result.found_pi
    string    缺陷发现发布计划ID，预设字段中，仅Bug有此字段。通过发布/迭代计划列表查询接口查询计划列表，返回参数中PlanVO里面的category=PI的对象的id字段就是迭代计划的ID。
  result.found_iteration
    string    缺陷发现迭代计划ID，预设字段中，仅Bug有此字段。通过发布/迭代计划列表查询接口查询计划列表，返回参数中PlanVO里面的category=Iteration的对象的id字段就是迭代计划的ID。
  result.reason_analysis
    string    分析原因。
  result.repair_solution
    string    修复方案。预设字段中，仅Bug有此字段。
  result.test_report
    string    测试报告。预设字段中，仅Bug有此字段。
  result.sys_no_repair_reason
    string    无需修复原因。预设字段中，仅Bug有此字段。
  result.sys_activation_reason
    string    激活原因。预设字段中，仅Bug有此字段。
  result.sys_return_reason
    string    退回原因。预设字段中，仅Bug有此字段。
  result.test_failures_times
    integer    回归不通过次数。预设字段中，仅Bug有此字段。
  result.close_type
    string    关闭类型。
  result.plan_owner.id
    string    用户Id
  result.plan_owner.name
    string    用户名称
  result.plan_owner.nick_name
    string    用户昵称
  result.doing_owner.id
    string    用户Id
  result.doing_owner.name
    string    用户名称
  result.doing_owner.nick_name
    string    用户昵称
  result.delivered_owner.id
    string    用户Id
  result.delivered_owner.name
    string    用户名称
  result.delivered_owner.nick_name
    string    用户昵称
  result.checking_owner.id
    string    用户Id
  result.checking_owner.name
    string    用户名称
  result.checking_owner.nick_name
    string    用户昵称
  result.test_owner.id
    string    用户Id
  result.test_owner.name
    string    用户名称
  result.test_owner.nick_name
    string    用户昵称
  result.develop_owner.id
    string    用户Id
  result.develop_owner.name
    string    用户名称
  result.develop_owner.nick_name
    string    用户昵称
  result.processing_owner.id
    string    用户Id
  result.processing_owner.name
    string    用户名称
  result.processing_owner.nick_name
    string    用户昵称
  result.fixed_owner.id
    string    用户Id
  result.fixed_owner.name
    string    用户名称
  result.fixed_owner.nick_name
    string    用户昵称
  result.researchanddevelop_owner.id
    string    用户Id
  result.researchanddevelop_owner.name
    string    用户名称
  result.researchanddevelop_owner.nick_name
    string    用户昵称
  result.analyse_owner.id
    string    用户Id
  result.analyse_owner.name
    string    用户名称
  result.analyse_owner.nick_name
    string    用户昵称
  result.plan_start_date
    string    计划开始时间。工作项的计划启动日期，用于项目进度管理和排期。
  result.expect_delivery_time
    string    期望完成时间。工作项的预期交付日期，用于跟踪工作项是否按期完成。
  result.plan_test_end_date
    string    计划测试结束时间。Bug类型工作项的计划测试完成日期，用于跟踪Bug修复后的测试进度。
  result.severity
    string    严重程度。Bug类型工作项的严重级别，用于评估Bug的影响范围和修复优先级。
  result.promised
    string    是否承诺。RR（原始需求）类型工作项的承诺状态标识，用于标记需求是否已承诺交付。
  result.recipient.[N].id
    string    用户Id
  result.recipient.[N].name
    string    用户名称
  result.recipient.[N].nick_name
    string    用户昵称
  result.sys_no_develop_reason
    string    无需研发原因。RR（原始需求）类型工作项不需要进行研发的原因说明。
  result.val_feature
    string    价值特性。SF/FE类型工作项对应的业务价值特性描述，用于关联业务价值和技术实现。
  result.function_scene
    string    功能场景。SF/FE类型工作项的功能应用场景描述，用于说明特性的使用场景和用户故事。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": {
    "assignee": {
      "id": "a360371833bf4c558f796fd707b44daf"
    },
    "category": "Task",
    "created_by": {
      "id": "a360371833bf4c558f796fd707b44daf"
    },
    "created_time": "2024-11-09T11:50:25Z",
    "custom_fields": [],
    "description": "\u003cp\u003e【任务背景】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【任务价值】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【任务详情】\u003c/p\u003e",
    "id": "1061975230944026625",
    "modified_by": {
      "id": "a360371833bf4c558f796fd707b44daf"
    },
    "modified_time": "2024-11-09T11:50:25Z",
    "number": "TASK20241109690657",
    "status": "Start",
    "title": "Task-01"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
