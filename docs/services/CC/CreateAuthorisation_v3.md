# CreateAuthorisation

网络实例所属租户授予云连接实例所属租户加载其网络实例的权限。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/authorisations`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --authorisation.cloud_connection_domain_id
    required    string    body    被授权云连接实例所属的账户ID。
  --authorisation.cloud_connection_id
    required    string    body    云连接实例ID。
  --authorisation.instance_id
    required    string    body    网络实例（VPC，VGW）的ID。
  --authorisation.instance_type
    required    string    body    授权网络实例的类型:
    - vpc：虚拟私有云
  --authorisation.project_id
    required    string    body    实例所属项目ID。
  --authorisation.region_id
    required    string    body    RegionID。
  --authorisation.description
    optional    string    body    实例描述。不支持 <>。
  --authorisation.name
    optional    string    body    实例名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateAuthorisation/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateAuthorisation/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authorisation": {
      "cloud_connection_domain_id": "ff808081797e287301799d6917aa2203",
      "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "description": "description",
      "instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "instance_type": "vpc",
      "name": "name",
      "project_id": "32f7402e18154ce5861c9989df956394",
      "region_id": "region-abc"
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateAuthorisation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID。
  authorisation.id
    string    实例ID。
  authorisation.name
    string    实例名称。
  authorisation.description
    string    实例描述。不支持 <>。
  authorisation.instance_id
    string    网络实例（VPC，VGW）的ID。
  authorisation.project_id
    string    实例所属项目ID。
  authorisation.region_id
    string    RegionID。
  authorisation.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  authorisation.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  authorisation.domain_id
    string    实例所属账号ID。
  authorisation.cloud_connection_id
    string    云连接实例ID。
  authorisation.status
    string    授权的状态。
  authorisation.instance_type
    string    授权实例的类型。
  authorisation.cloud_connection_domain_id
    string    被授权云连接实例所属的账户ID。
  authorisation.is_loaded_by_cloud_connection
    boolean    是否已经被云连接加载。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "authorisation": {
    "cloud_connection_domain_id": "XXX",
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T08:03:51Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_id": "XXX",
    "instance_type": "vpc",
    "is_loaded_by_cloud_connection": false,
    "name": "",
    "project_id": "XXX",
    "region_id": "region_id",
    "status": "authorized",
    "updated_at": "2022-09-20T08:03:51Z"
  },
  "request_id": "6a1865ef10104295db6e3b641284b3ed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
