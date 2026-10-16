# ShowTenantIssueList

需要获取当前登录用户在租户空间中的所有工作项列表。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/tenant/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --issue_type
    optional    string    query    工作项类型
  --project_id
    optional    string    query    项目32位UUID
  --filter.[N].{*}.operator
    optional    string    body    条件类型{&&,||}
  --filter.[N].{*}.values.[N]
    optional    array<string>    body    条件值
  --filter_mode
    optional    string    body    过滤模式
  --page.page_no
    optional    integer    body    页数
  --page.page_size
    optional    integer    body    单页大小
  --return_fields.[N]
    optional    array<string>    body    返回字段
  --sort.[N].asc
    optional    boolean    body    是否升序
  --sort.[N].field
    optional    string    body    排序字段
```

## 请求示例

1. 执行 `hcloud ProjectMan ShowTenantIssueList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ShowTenantIssueList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filter": [
      {
        "{*}": {
          "operator": "value",
          "values": [
            {}
          ]
        }
      }
    ],
    "filter_mode": "value",
    "page": {
      "page_no": 1,
      "page_size": 1
    },
    "return_fields": [
      {}
    ],
    "sort": [
      {
        "asc": true,
        "field": "value"
      }
    ]
  },
  "query": {
    "issue_type": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan ShowTenantIssueList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    success：响应成功。
    error：响应失败
  message
    string    **参数解释**：
    信息。
    **取值范围**：
    不涉及
  result.[N].id
    string    **参数解释**：
    工作项ID。
    **取值范围**：
    不涉及。
  result.[N].number
    string    **参数解释**：
    工作项编号。
    **取值范围**：
    不涉及。
  result.[N].type
    string    **参数解释**：
    工作项类型。
    **取值范围**：
    不涉及。
  result.[N].stay_days
    integer    **参数解释**：
    停留天数。
    **取值范围**：
    不涉及。
  result.[N].tenant_id
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  result.[N].created_date
    string    **参数解释**：
    工作项创建时间。
    **取值范围**：
    不涉及。
  result.[N].title
    string    **参数解释**：
    工作项标题。
    **取值范围**：
    不涉及。
  result.[N].security_level.id
    string    **参数解释**：
    密级字段ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  result.[N].security_level.display_value
    string    **参数解释**：
    密级字段名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  result.[N].security_level.value
    string    **参数解释**：
    用户自定义的密级字段的值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  result.[N].security_level.code
    string    **参数解释**：
    密级编码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  result.[N].security_level.sequence
    number    **参数解释**：
    密级排序值，越大级别越高。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": [
    {
      "created_date": "string",
      "id": "string",
      "number": "string",
      "security_level": {
        "code": 1107549762994176003,
        "display_value": "机密",
        "id": 1156523950560911388,
        "sequence": 1,
        "value": 1107549762994176003
      },
      "stay_days": 0,
      "tenant_id": "string",
      "title": "string",
      "type": "string"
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
