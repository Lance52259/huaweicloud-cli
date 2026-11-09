# SearchResources

Returns a list of Resources

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/resources/search`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --type
    required    string    body    资源类型
  --ep_id.[N]
    optional    array<string>    body    企业项目id
  --limit
    optional    integer    body    分页限制
  --marker
    optional    string    body    分页参数
  --name.[N]
    optional    array<string>    body    名称
  --project_id.[N]
    optional    array<string>    body    项目id
  --properties.[N].field
    optional    string    body    搜索字段
  --properties.[N].value.[N]
    optional    array<string>    body    搜索值
  --region_id.[N]
    optional    array<string>    body    区域id
  --tags.[N].key
    optional    string    body    标签key
  --tags.[N].value.[N]
    optional    array<string>    body    标签值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config SearchResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config SearchResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ep_id": [
      {}
    ],
    "limit": 0,
    "marker": "string",
    "name": [
      {}
    ],
    "project_id": [
      {}
    ],
    "properties": [
      {
        "field": "string",
        "value": [
          {}
        ]
      }
    ],
    "region_id": [
      {}
    ],
    "tags": [
      {
        "key": "string",
        "value": [
          {}
        ]
      }
    ],
    "type": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config SearchResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N]
    array<string>    资源列表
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
    "current_count": 0,
    "next_marker": "string"
  },
  "resources": [
    {
      "checksum": "string",
      "created": "string",
      "ep_id": "string",
      "ep_name": "string",
      "id": "string",
      "name": "string",
      "project_id": "string",
      "project_name": "string",
      "properties": {
        "{*}": {}
      },
      "provider": "string",
      "provisioning_state": "string",
      "region_id": "string",
      "state": "string",
      "tags": {
        "{*}": "string"
      },
      "type": "string",
      "updated": "string"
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
