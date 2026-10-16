# ListPolicyAssignments

列出用户的合规规则

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --policy_assignment_name
    optional    string    query    合规规则名称
```

## 请求示例

1. 执行 `hcloud Config ListPolicyAssignments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListPolicyAssignments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "policy_assignment_name": "value"
  }
}
```

```bash
hcloud Config ListPolicyAssignments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "value": [
    {
      "created": "2020-11-20T07:03:00",
      "created_by": "custom",
      "description": "云硬盘未挂载给任何云服务器，视为“不合规”",
      "id": "5fb76a240f2daf0b9662a04d",
      "name": "volume-inuse-check",
      "parameters": {},
      "policy_definition_id": "5fa36558aa1e6afc05a3d0a7",
      "policy_filter": {
        "region_id": null,
        "resource_id": null,
        "resource_provider": "evs",
        "resource_type": "volumes",
        "tag_key": null,
        "tag_value": null
      },
      "state": "Enabled",
      "tags": [
        {
          "key": "tagkey",
          "value": "tagValue"
        }
      ],
      "target_id": null,
      "target_type": null,
      "updated": "2020-11-20T07:03:00"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
