# ShowCocIssuesDetail

ShowCocIssuesDetail 获取问题单详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/external/issues/{{ticket_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ticket_id
    required    string    path    问题单号
```

## 请求示例

```bash
hcloud COC ShowCocIssuesDetail --cli-profile=profileName --ticket_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data.ticket_type
    string    问题类型
  data.level
    string    问题等级
  data.impacted_cloud_services
    string    影响服务
  data.root_cause_cloud_service
    string    责任服务
  data.root_cause_type
    string    根因类型
  data.root_cause_comment
    string    根因分析
  data.solution
    string    解决方案
  data.issue_contact_person
    string    问题接口人id
  data.reproduce_probability
    string    重现概率
  data.issue_version
    string    发现问题的版本号
  data.title
    string    问题标题
  data.virtual_schedule_type
    string    排班类型
  data.regions
    string    区域
  data.description
    string    描述
  data.fount_time
    integer    发现时间
  data.is_common_issue
    boolean    是否共性问题
  data.is_need_change
    boolean    是否需要变更
  data.creator
    string    创建人
  data.operator
    string    操作人
  data.ticket_id
    string    问题单id
  data.assignee
    string    责任人
  data.work_flow_status
    string    问题单状态
  data.phase
    string    阶段
  data.update_time
    integer    更新时间
  data.create_time
    integer    创建时间
  data.is_deleted
    boolean    是否删除
  data.enum_data_list.[N].filed_key
    string    字段KEY 标识哪个字段
  data.enum_data_list.[N].enum_key
    string    枚举KEY
  data.enum_data_list.[N].name_zh
    string    中文名称
  data.enum_data_list.[N].name_en
    string    英文名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "assignee": "25819b46251b46218bf6ad238ddd860c",
    "create_time": 1705025720537,
    "creator": "25819b46251b46218bf6ad238ddd860c",
    "description": "test",
    "enum_data_list": [
      {
        "enum_key": "6476f89204a797573e827e2d",
        "filed_key": "current_cloud_service_id",
        "name_en": "COC-CIM",
        "name_zh": "COC-CIM"
      }
    ],
    "fount_time": 1705025720537,
    "impacted_cloud_services": "64f616f2f956aa57c42790af",
    "is_common_issue": true,
    "is_deleted": true,
    "is_need_change": true,
    "issue_contact_person": "25819b46251b46218bf6ad238ddd860c",
    "issue_version": "test",
    "level": "issues_level_2000",
    "operator": "25819b46251b46218bf6ad238ddd860c",
    "phase": "issues_phase_3000",
    "regions": "br-iaas-dgfd6",
    "reproduce_probability": "issues_reproduce_probability_3000",
    "root_cause_cloud_service": "64f616f2f956aa57c42790af",
    "root_cause_comment": "test",
    "root_cause_type": "issues_root_cause_type_5000",
    "solution": "test",
    "ticket_id": "ISU20240528162217012349222",
    "ticket_type": "issues_type_4000",
    "title": "test",
    "update_time": 1705025720537,
    "virtual_schedule_type": "issues_mgmt_virtual_schedule_type_2000",
    "work_flow_status": "issues_work_flow_status_4000"
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
