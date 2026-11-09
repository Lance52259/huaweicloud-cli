# ShowTrackedResourceDetail

查询当前用户资源记录器收集的单个资源。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/tracked-resources/{{resource_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --resource_id
    required    string    path    资源ID
```

## 请求示例

```bash
hcloud Config ShowTrackedResourceDetail --cli-profile=profileName --domain_id=value --resource_id=value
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
  state
    string    资源状态，保有中（Normal）/已删除(Deleted)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "checksum": "3a0075409edb156a74e041b7479f0d5993be1d62b4ccd2af3a1dd01ec80c8b39",
  "created": "2019-11-20T06:24:43Z",
  "ep_id": "0",
  "ep_name": "default",
  "id": "00337e93-82d1-40ca-911f-07cff94587cc",
  "name": "dev_machine",
  "project_id": "39c2af998c334ed6bcbb75b27318f7cc",
  "project_name": "regionid1",
  "properties": {
    "cidr": "192.168.0.0/16",
    "status": "OK"
  },
  "provider": "vpc",
  "provisioning_state": "Succeeded",
  "region_id": "regionid1",
  "tags": {
    "usage": "mm1"
  },
  "type": "vpcs",
  "updated": "2020-07-17T08:30:52Z"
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
