# ShowTenantIssueList

需要获取当前登录用户在租户空间中的所有工作项列表。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/tenant/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ShowTenantIssueList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ShowTenantIssueList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filter": [
      {
        "{*}": {
          "operator": "||",
          "values": [
            {}
          ]
        }
      }
    ],
    "filter_mode": "string",
    "page": {
      "page_no": 10,
      "page_size": 10
    },
    "return_fields": [
      {}
    ],
    "sort": [
      {
        "asc": true,
        "field": "string"
      }
    ]
  },
  "query": {
    "issue_type": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ShowTenantIssueList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
