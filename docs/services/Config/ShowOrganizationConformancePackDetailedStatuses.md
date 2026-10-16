# ShowOrganizationConformancePackDetailedStatuses

查看指定组织合规规则包在成员帐号中的部署状态详情。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/detailed-statuses`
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
  --domain_id
    optional    string    query    帐号ID。
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --organization_conformance_pack_id
    optional    string    query    组织合规规则包ID。
  --state
    optional    string    query    部署状态，区分大小写
```

## 请求示例

1. 执行 `hcloud Config ShowOrganizationConformancePackDetailedStatuses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowOrganizationConformancePackDetailedStatuses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "organization_id": "value"
  },
  "query": {
    "conformance_pack_name": "value",
    "domain_id": "value",
    "limit": 1,
    "marker": "value",
    "organization_conformance_pack_id": "value",
    "state": "value"
  }
}
```

```bash
hcloud Config ShowOrganizationConformancePackDetailedStatuses --cli-profile=profileName --cli-jsonInput=request.json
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
  "statuses": [
    {
      "conformance_pack_id": "d02b7fa9d5a74e638c1402d0868f71fd",
      "conformance_pack_name": "org_conformance_pack_name-e35r",
      "created_at": "2023-01-17T09:38:26.165Z",
      "domain_id": "d02b7fa9d5a74e638c1402d0868f71fd",
      "error_message": "null,",
      "state": "CREATE_SUCCESSFUL",
      "updated_at": "2023-01-17T09:38:26.165Z"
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
