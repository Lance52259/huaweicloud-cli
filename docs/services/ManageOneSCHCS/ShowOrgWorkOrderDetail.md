# ShowOrgWorkOrderDetail

查询本组织下流程实例详情

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/workorder/v3.0/management/workorders/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --id
    required    string    path    流程实例ID
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowOrgWorkOrderDetail --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "",
  "applicant": "d3c54aef2c0242fbbe53328b11fca1b7",
  "cancel_flag": true,
  "completion_time": null,
  "create_time": 1725953680904,
  "current_handler": "d3c54aef2c0242fbbe53328b11fca1b7",
  "current_handler_name": "user_01",
  "description": "",
  "id": "20240910153459193954",
  "model_id": "f8a7c824-b8c3-446a-9b93-1c32202f2244",
  "model_type_id": "problem_consultation",
  "name": "test_workorder_name",
  "order_variables": [
    {
      "attr": "0",
      "attrs": {
        "max_length": 255,
        "min_length": 1
      },
      "code": "order_code",
      "extend_value": null,
      "field_sequence": 0,
      "id": "962531c8-e6de-4048-b134-59f0c2b02206",
      "is_display": false,
      "is_system": 1,
      "main_id": null,
      "name": "code",
      "name_en": null,
      "remark": "",
      "type_code": "input",
      "type_id": 1,
      "type_name": "Text",
      "uri": "icon-character",
      "value": "20240910153459193954"
    }
  ],
  "organization_id": null,
  "proc_inst_id": "701974b1-3080-411f-9aeb-6096b385af6f",
  "reject_to_application_flag": true,
  "status": "processing",
  "task_briefs": [
    {
      "can_deal": true,
      "handler_id": "d3c54aef2c0242fbbe53328b11fca1b7",
      "handler_name": "bss_admin",
      "task_def_key": "Activity_0e9u4sa",
      "task_id": "503aff2b-a5ed-4f66-99f5-140664dcca73",
      "task_name": "task_name_001"
    }
  ],
  "task_id": "503aff2b-a5ed-4f66-99f5-140664dcca73",
  "task_ids": "503aff2b-a5ed-4f66-99f5-140664dcca73",
  "task_name": "task_name_001",
  "unified_model_id": "problem_consultation"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
