# UpdateOrganizationConformancePack

更新用户的组织合规规则包。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/{{conformance_pack_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --conformance_pack_id
    required    string    path    合规规则包ID。
  --organization_id
    required    string    path    组织ID。
  --name
    required    string    body    组织合规规则包名称。
  --excluded_accounts.[N]
    optional    array<string>    body    排除配置合规包的帐号。
  --vars_structure.[N].var_key
    optional    string    body    参数名称。
  --vars_structure.[N].var_value
    optional    object    body    参数的值。
```

## 请求示例

1. 执行 `hcloud Config UpdateOrganizationConformancePack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config UpdateOrganizationConformancePack --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "excluded_accounts": [
      {}
    ],
    "name": "value",
    "vars_structure": [
      {
        "var_key": "value",
        "var_value": "value"
      }
    ]
  },
  "path": {
    "conformance_pack_id": "value",
    "organization_id": "value"
  }
}
```

```bash
hcloud Config UpdateOrganizationConformancePack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_at
    string    组织合规规则包创建时间。
  org_conformance_pack_id
    string    组织合规规则包ID。
  org_conformance_pack_name
    string    组织合规规则包名称。
  org_conformance_pack_urn
    string    组织合规规则包资源唯一标识。
  organization_id
    string    组织ID
  owner_id
    string    组织合规规则包创建者。
  updated_at
    string    组织合规规则包更新时间。
  vars_structure
    array    合规规则包参数。
  vars_structure.var_key
    string    参数名称。
  vars_structure.var_value
    object    参数的值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "string",
  "org_conformance_pack_id": "string",
  "org_conformance_pack_name": "string",
  "org_conformance_pack_urn": "string",
  "organization_id": "string",
  "owner_id": "string",
  "updated_at": "string",
  "vars_structure": [
    {
      "var_key": "string",
      "var_value": {}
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
### 错误响应示例（HTTP 404）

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
