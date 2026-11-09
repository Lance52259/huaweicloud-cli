# CreateOrganizationConformancePack

创建新的组织合规规则包。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/organizations/{{organization_id}}/conformance-packs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    组织合规包信息语言，默认为"en-us"英文
  --organization_id
    required    string    path    组织ID。
  --name
    required    string    body    组织合规规则包名称。
  --excluded_accounts.[N]
    optional    array<string>    body    排除配置合规包的帐号。
  --template_body
    optional    string    body    自定义合规规则包内容。
  --template_key
    optional    string    body    预定义合规规则包模板名称。
  --template_uri
    optional    string    body    合规规则包模板OBS地址。
  --vars_structure.[N].var_key
    optional    string    body    参数名称。
  --vars_structure.[N].var_value
    optional    object    body    参数的值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config CreateOrganizationConformancePack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CreateOrganizationConformancePack --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "excluded_accounts": [
      {}
    ],
    "name": "string",
    "template_body": "string",
    "template_key": "string",
    "template_uri": "string",
    "vars_structure": [
      {
        "var_key": "string",
        "var_value": {}
      }
    ]
  },
  "path": {
    "organization_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config CreateOrganizationConformancePack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  org_conformance_pack_id
    string    组织合规规则包ID。
  org_conformance_pack_name
    string    组织合规规则包名称。
  owner_id
    string    组织合规规则包创建者。
  organization_id
    string    组织ID
  org_conformance_pack_urn
    string    组织合规规则包资源唯一标识。
  vars_structure.[N].var_key
    string    参数名称。
  vars_structure.[N].var_value
    object    参数的值。
  created_at
    string    组织合规规则包创建时间。
  updated_at
    string    组织合规规则包更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2023-02-28T09:39:19Z",
  "org_conformance_pack_id": "d02b7fa9d5a74e638c1402d0868f71fd",
  "org_conformance_pack_name": "org_conformance_pack_name-e35r",
  "org_conformance_pack_urn": "rms::a1b2c043fab784a45ad88f5ef6a4bdaas:organizationConformancePack:o-doxbpkzqsdd51ti1k27w2y8fitakrknp/d02b7fa9d5a74e638c1402d0868f71fd",
  "organization_id": "o-doxbpkzqsdd51ti1k27w2y8fitakrknp",
  "owner_id": "a1b2c043fab784a45ad88f5ef6a4bdaas",
  "updated_at": "2023-02-28T09:39:19Z"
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
