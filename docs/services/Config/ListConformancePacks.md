# ListConformancePacks

列举用户的合规规则包。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/conformance-packs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --conformance_pack_name
    optional    string    query    合规规则包名称。
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ListConformancePacks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListConformancePacks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "conformance_pack_name": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ListConformancePacks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value.[N].id
    string    合规规则包ID。
  value.[N].name
    string    合规规则包名称。
  value.[N].stack_id
    string    资源栈（stack）的唯一ID。
  value.[N].stack_name
    string    资源栈（stack）的名称。
  value.[N].deployment_id
    string    部署ID。
  value.[N].created_at
    string    合规规则包创建时间。
  value.[N].updated_at
    string    合规规则包更新时间。
  value.[N].template_key
    string    预定义合规规则包模板名称。
  value.[N].template_uri
    string    合规规则包模板OBS地址
  value.[N].agency_name
    string    委托名称
  value.[N].status
    string    合规规则包部署状态。
  value.[N].error_message
    string    部署或删除合规规则包错误时的错误信息
  value.[N].vars_structure.[N].var_key
    string    参数名称。
  value.[N].vars_structure.[N].var_value
    object    参数的值。
  value.[N].created_by
    string    创建者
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
  "value": [
    {
      "created_at": "2023-02-28T09:39:19Z",
      "deployment_id": "deployment_id_1234",
      "error_message": "policy assignments exceed quota",
      "id": "a0123456789",
      "name": "conformance_pack_name-e35r",
      "stack_id": "stack-id-1234",
      "stack_name": "stack-name-1234",
      "status": "CREATE_FAILED",
      "updated_at": "2023-02-28T09:39:19Z",
      "vars_structure": [
        {
          "var_key": "test",
          "var_value": "test"
        }
      ]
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
