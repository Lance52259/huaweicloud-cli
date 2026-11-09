# CreateTicket

创建变更单或问题单的接口，通过路径参数ticket_type区分需要创建的工单类型。ticket_type为change表示要创建变更单，ticket_type为issues_mgmt为创建问题单。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/{{ticket_type}}/tickets`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ticket_type
    required    string    path    **参数解释：**
    需要创建的工单类型，如需创建变更单传值change，如需创建问题单传值issues_mgmt。
    **约束限制：**
    不涉及
    **取值范围：**
    枚举值：change/issues_mgmt
    当前支持的工单类型：变更单传值change，问题单传值issues_mgmt
    **默认取值：**
    incident
  --change_guides
    optional    string    body    **参数解释：**
    变更指导书ID。
    **约束限制：**
    当ticket_type为change创建变更单，且任务选择变更指导书时，该字段必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --change_notes
    optional    string    body    **参数解释：**
    变更单描述。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --change_scene_id
    optional    string    body    **参数解释：**
    变更场景。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。
    **取值范围：**
    取配置页面【流程管理】下“变更场景”TAB页中列表属性ID列的值，示例：GOCMLL06
    **默认取值：**
    不涉及
  --change_scheme
    optional    string    body    **参数解释：**
    任务类型，可选作业或者变更指导书两种。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。当取值为change_scheme_guides时，请求参数change_guides必填。当取值为change_scheme_runbook时，参数plan_task_sub_type、plan_task_id、plan_task_name和plan_task_params必填。
    **取值范围：**
    枚举值
    change_scheme_runbook：作业
    change_scheme_guides：变更指导书
    **默认取值：**
    不涉及
  --change_type
    optional    string    body    **参数解释：**
    变更类型。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。
    **取值范围：**
    枚举值
    change_type_conventional：常规变更
    change_type_urgentu：紧急变更
    **默认取值：**
    不涉及
  --commit_upload_attachment
    optional    string    body    **参数解释：**
    问题单附件，上传附件ID。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --current_cloud_service_id
    optional    string    body    **参数解释：**
    归属应用。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    body    **参数解释：**
    问题单描述信息。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --enterprise_project
    optional    string    body    **参数解释：**
    企业项目ID
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段必填。
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --fount_time
    optional    integer    body    **参数解释：**
    发现时间，时间戳。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --is_start_process
    optional    boolean    body    **参数解释：**
    是否启动流程，当此值为false时，创建出来的工单为草稿状态。此值默认为true，创建出来的工单状态为未受理状态。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --issue_contact_person
    optional    string    body    **参数解释：**
    问题单责任人工号ID。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。如需指定问题单责任人，则该字段必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --level
    optional    string    body    **参数解释：**
    工单级别。
    **约束限制：**
    不涉及
    **取值范围：**
    当ticket_type为change创建变更单时，枚举值
    change_level_010 -- A级变更
    change_level_020 -- B级变更
    change_level_030 -- C级变更
    change_level_040 -- D级变更
    当ticket_type为issues_mgmt创建问题单时，枚举值
    issues_level_1000 -- 致命
    issues_level_2000 -- 严重
    issues_level_3000 -- 一般
    issues_level_4000 -- 提示
    **默认取值：**
    不涉及
  --location_id
    optional    string    body    **参数解释：**
    变更区域ID。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --plan_task_id
    optional    string    body    **参数解释：**
    需要执行的作业ID。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。当任务类型change_scheme取值为change_scheme_runbook时，该值必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --plan_task_name
    optional    string    body    **参数解释：**
    需要执行的作业名称。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。当任务类型change_scheme取值为change_scheme_runbook时，该值必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --plan_task_params
    optional    string    body    **参数解释：**
    执行作业时所需的参数信息。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。当任务类型change_scheme取值为change_scheme_runbook时，该值必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --plan_task_sub_type
    optional    string    body    **参数解释：**
    预案子类型。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填。当任务类型change_scheme取值为change_scheme_runbook时，该值必填。
    **取值范围：**
    枚举值
    CUSTOMIZATION：自定义作业
    COMMUNAL：公共作业
    **默认取值：**
    不涉及
  --regions
    optional    string    body    **参数解释：**
    问题单所属Region，此处传RegionID，多个Region用英文逗号隔开。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --root_cause_cloud_service
    optional    string    body    **参数解释：**
    归属应用。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --schedule_scenes
    optional    string    body    **参数解释：**
    问题单责任人从排班中获取，该值为排班场景ID。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --source
    optional    string    body    **参数解释：**
    问题单来源。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。
    **取值范围：**
    当ticket_type为issues_mgmt创建问题单时，枚举值
    issues_mgmt_associated_type_1000 -- 事件
    issues_mgmt_associated_type_4000 -- 运维主动发现
    issues_mgmt_associated_type_2000 -- 告警
    issues_mgmt_associated_type_3000 -- WarRoom
    **默认取值：**
    不涉及
  --source_id
    optional    string    body    **参数解释：**
    问题单来源工单单号。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。当source的值为issues_mgmt_associated_type_1000、issues_mgmt_associated_type_2000或issues_mgmt_associated_type_3000时，必填。需要填写关联的工单单号。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sub_tickets.[N]
    optional    array<string>    body    **参数解释：**
    变更子单的信息，包含变更单涉及的服务和Region信息。
    **约束限制：**
    当ticket_type为change创建变更单时，该字段必填且有效，当ticket_type非change时，该字段可置空。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --ticket_type
    optional    string    body    **参数解释：**
    问题单类型，通过访问 云运维中心-->基础配置-->流程管理页签下问题流程-->问题类别可查询所有可传递的问题类型，此处传递问题类型ID。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，必填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --title
    optional    string    body    **参数解释：**
    工单标题。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --virtual_schedule_role
    optional    string    body    **参数解释：**
    问题单责任人从排班中获取，该值为排班角色ID。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段选填。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --virtual_schedule_type
    optional    string    body    **参数解释：**
    问题单处理人类型。
    **约束限制：**
    当ticket_type为issues_mgmt创建问题单时，该字段必填。
    **取值范围：**
    当ticket_type为issues_mgmt创建问题单时，枚举值
    issues_mgmt_virtual_schedule_type_1000 -- 排班
    issues_mgmt_virtual_schedule_type_2000 -- 个人
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateTicket --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateTicket --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "change_guides": "string",
    "change_notes": "变更描述信息",
    "change_scene_id": "string",
    "change_scheme": "string",
    "change_type": "change_type_conventional",
    "commit_upload_attachment": "string",
    "current_cloud_service_id": "string",
    "description": "问题单描述信息",
    "enterprise_project": "string",
    "fount_time": 1716968654000,
    "is_start_process": true,
    "issue_contact_person": "string",
    "level": "string",
    "location_id": "string",
    "plan_task_id": "string",
    "plan_task_name": "string",
    "plan_task_params": "string",
    "plan_task_sub_type": "string",
    "regions": "string",
    "root_cause_cloud_service": "string",
    "schedule_scenes": "string",
    "source": "string",
    "source_id": "string",
    "sub_tickets": [
      {}
    ],
    "ticket_type": "string",
    "title": "变更单标题",
    "virtual_schedule_role": "string",
    "virtual_schedule_type": "string"
  },
  "path": {
    "ticket_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateTicket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data.is_start_process_async
    boolean    **参数解释：**
    是否异步启动流程，该值固定值true，表示后台创建工单为异步流程。
    **取值范围：**
    true
    **默认取值：**
    true
  data.is_update_null
    boolean    **参数解释：**
    是否重新提交空字段。
    **取值范围：**
    false
    **默认取值：**
    false
  data.is_return_full_info
    boolean    **参数解释：**
    是否返回全部字段。
    **取值范围：**
    false
    **默认取值：**
    false
  data.is_start_process
    boolean    **参数解释：**
    是否启动流程，当此值为false时，创建出来的工单为草稿状态。此值默认为true，创建出来的工单状态为未受理状态。
    **取值范围：**
    false
    **默认取值：**
    false
  data.ticket_id
    string    **参数解释：**
    新创建的工单单号。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  data.id
    string    **参数解释：**
    新创建的工单单号唯一ID。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "f9990e23-188f-4979-b5e8-57d265cfc90d",
    "is_return_full_info": false,
    "is_start_process": true,
    "is_start_process_async": true,
    "is_update_null": false,
    "ticket_id": "CM202506241152560174680890"
  },
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": null,
  "error_code": "GOM.00007256",
  "error_msg": "参数错误",
  "provider_code": 49
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
