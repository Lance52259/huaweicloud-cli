# RemoveResourceFromGroup

从资源组中移除一个资源，需要当前用户有resourcecenter:group:removeResource权限。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`DELETE /v1/resource-center/groups/{{group_id}}/resources/{{resource_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    资源组ID
  --resource_id
    required    string    path    资源ID
```

## 请求示例

```bash
hcloud RC RemoveResourceFromGroup --cli-profile=profileName --group_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    资源id
  name
    string    资源名称
  provider
    string    云服务名称
  type
    string    资源类型
  region_id
    string    区域id
  project_id
    string    Openstack中的项目id
  project_name
    string    Openstack中的项目名称
  ep_id
    string    企业项目id
  ep_name
    string    企业项目名称
  checksum
    string    资源详情校验码
  created
    string    资源创建时间
  updated
    string    资源更新时间
  provisioning_state
    string    资源操作状态
  tags.{*}
    string    资源Tag
  properties.{*}
    object    资源详细属性
  group_id
    string    资源组id
  state
    string    资源状态，保有中（Normal）/已删除(Deleted)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "checksum": "6e0271b107b764b19acb235f45c0d852f72104fe1d4b32970686e7eae8e87bf4",
  "created": "2020-02-29T09:39:19Z",
  "ep_id": "0",
  "ep_name": "default",
  "group_id": "",
  "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
  "name": "elb-265a",
  "project_id": "05498e12458025102ff5c0061a584a9f",
  "project_name": "cn-north-4_region_service",
  "properties": {
    "admin_state_up": true,
    "created_at": "2020-02-29T09:39:19",
    "description": "",
    "enterprise_project_id": "0",
    "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
    "listeners": [
      {
        "id": "37de3be0-1803-43e2-9bb5-243b4b30b771"
      }
    ],
    "name": "elb-265a",
    "operating_status": "ONLINE",
    "pools": [
      {
        "id": "a7ae4e7f-3e97-48ea-bdbc-334684aafac4"
      }
    ],
    "project_id": "05498e12458025102ff5c0061a584a9f",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "tags": [],
    "tenant_id": "05498e12458025102ff5c0061a584a9f",
    "updated_at": "2020-02-29T09:39:19",
    "vip_address": "192.168.1.127",
    "vip_port_id": "5968aa0e-df6a-42c8-adc3-af6acd482163",
    "vip_subnet_id": "4f91dfd8-cc4f-4c84-bbfd-8518e6b60cad"
  },
  "provider": "elb",
  "provisioning_state": "Succeeded",
  "purchase_model": "free",
  "region_id": "cn-north-4",
  "tags": {},
  "type": "loadbalancers",
  "updated": "2020-02-29T09:39:19Z"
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
### 错误响应示例（HTTP 401）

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
### 错误响应示例（HTTP 404）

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
