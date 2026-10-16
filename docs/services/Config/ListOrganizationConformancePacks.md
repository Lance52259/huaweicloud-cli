# ListOrganizationConformancePacks

列举用户的组织合规规则包。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/organizations/{{organization_id}}/conformance-packs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --organization_id
    required    string    path    组织ID。
  --conformance_pack_name
    optional    string    query    合规规则包名称。
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --organization_conformance_pack_id
    optional    string    query    组织合规规则包ID。
```

## 请求示例

1. 执行 `hcloud Config ListOrganizationConformancePacks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListOrganizationConformancePacks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "organization_id": "value"
  },
  "query": {
    "conformance_pack_name": "value",
    "limit": 1,
    "marker": "value",
    "organization_conformance_pack_id": "value"
  }
}
```

```bash
hcloud Config ListOrganizationConformancePacks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "organization_conformance_packs": [
    {
      "created_at": "2023-02-28T09:39:19Z",
      "org_conformance_pack_id": "d02b7fa9d5a74e638c1402d0868f71fd",
      "org_conformance_pack_name": "org_conformance_pack_name-e35r",
      "org_conformance_pack_urn": "rms::a1b2c043fab784a45ad88f5ef6a4bdaas:organizationConformancePack:o-doxbpkzqsdd51ti1k27w2y8fitakrknp/d02b7fa9d5a74e638c1402d0868f71fd",
      "organization_id": "o-doxbpkzqsdd51ti1k27w2y8fitakrknp",
      "owner_id": "a1b2c043fab784a45ad88f5ef6a4bdaas",
      "updated_at": "2023-02-28T09:39:19Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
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
