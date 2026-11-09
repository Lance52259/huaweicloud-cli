# ListResources

返回当前租户下特定资源类型的资源，需要当前用户有resourcecenter::listResourceByType权限。比如查询云服务器，对应的RC资源类型是ecs.cloudservers，其中provider为ecs，type为cloudservers。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`GET /v1/resource-center/provider/{{provider}}/type/{{type}}/resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --provider
    required    string    path    云服务名称
  --type
    required    string    path    资源类型名称
  --ep_id
    optional    string    query    企业项目ID
  --group_id
    optional    string    query    资源组ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --region_id
    optional    string    query    区域ID
  --tag
    optional    object    query    标签
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RC ListResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RC ListResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "provider": "value",
    "type": "value"
  },
  "query": {
    "ep_id": "value",
    "group_id": "value",
    "limit": 1,
    "marker": "value",
    "region_id": "value",
    "tag": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RC ListResources --cli-profile=profileName --cli-jsonInput=request.json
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
    "current_count": 2,
    "next_marker": null
  },
  "resources": [
    {
      "checksum": "89ca775e88e04b2c200ccbf9e219ad0d7da42e3f446e5c953d443288134eec41",
      "created": "2020-02-21T08:41:05Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "7ffd8564-d88a-4bc9-ab51-d8b79a57d0e6",
      "name": "vpc-489c",
      "project_id": "059b5e0a2500d5552fa1c00adada8c06",
      "project_name": "cn-north-7",
      "properties": {
        "cidr": "192.168.0.0/16",
        "status": "OK"
      },
      "provider": "vpc",
      "provisioning_state": "Succeeded",
      "region_id": "cn-north-7",
      "tags": {
        "use": "test"
      },
      "type": "vpcs",
      "updated": "2020-02-21T08:41:05Z"
    },
    {
      "checksum": "db2aad42804951c03a724b7501da9b6b4c14d319dd319d76bb7c658f256a37b0",
      "created": "2020-02-24T08:43:05Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "b63b33b7-f48c-4048-995b-0445d124a445",
      "name": "VPC_TEST3_20200224163856",
      "project_id": "059b5e0a2500d5552fa1c00adada8c06",
      "project_name": "cn-north-7",
      "properties": {
        "cidr": "192.168.0.0/16",
        "status": "OK"
      },
      "provider": "vpc",
      "provisioning_state": "Succeeded",
      "region_id": "cn-north-7",
      "tags": {
        "use": "test1"
      },
      "type": "vpcs",
      "updated": "2020-08-11T11:55:08Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
