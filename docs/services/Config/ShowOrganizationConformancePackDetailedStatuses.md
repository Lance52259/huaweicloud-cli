# ShowOrganizationConformancePackDetailedStatuses

查看指定组织合规规则包在成员帐号中的部署状态详情。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/detailed-statuses`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Config ShowOrganizationConformancePackDetailedStatuses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowOrganizationConformancePackDetailedStatuses --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ShowOrganizationConformancePackDetailedStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statuses.[N].domain_id
    string    成员帐号ID。
  statuses.[N].conformance_pack_id
    string    合规规则包ID。
  statuses.[N].conformance_pack_name
    string    合规规则包名称。
  statuses.[N].state
    string    合规规则包部署状态
  statuses.[N].error_message
    string    部署或删除组织合规规则包错误时的错误信息
  statuses.[N].created_at
    string    创建时间。
  statuses.[N].updated_at
    string    更新时间。
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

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
