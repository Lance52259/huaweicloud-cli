# ShowCloudConnection

查询云连接实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connections/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud CC ShowCloudConnection/v3 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  cloud_connection.id
    string    实例ID。
  cloud_connection.name
    string    实例名称。
  cloud_connection.description
    string    实例描述。不支持 <>。
  cloud_connection.domain_id
    string    实例所属账号ID。
  cloud_connection.enterprise_project_id
    string    实例所属企业项目ID。
  cloud_connection.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  cloud_connection.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  cloud_connection.tags.[N].key
    string    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  cloud_connection.tags.[N].value
    string    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  cloud_connection.status
    string    云连接实例的状态。ACTIVE：表示状态可用。
  cloud_connection.sites.[N]
    array<string>    站点列表。
  cloud_connection.site_peerings.[N]
    array<string>    站点对等连接列表。
  cloud_connection.admin_state_up
    boolean    云连接实例的管理状态。
  cloud_connection.used_scene
    string    云连接使用场景。
    - VPC：虚拟私有云。
  cloud_connection.network_instance_number
    integer    云连接实例关联网络实例的个数。
  cloud_connection.bandwidth_package_number
    integer    云连接实例关联带宽包的个数。
  cloud_connection.inter_region_bandwidth_number
    integer    云连接实例关联域间带宽的个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_connection": {
    "admin_state_up": true,
    "bandwidth_package_number": 0,
    "created_at": "2023-09-20T08:28:28Z",
    "description": "cloud-connection-description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXX",
    "inter_region_bandwidth_number": 0,
    "name": "cloud-connection-name",
    "network_instance_number": 0,
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T08:28:28Z",
    "used_scene": "vpc"
  },
  "request_id": "c4a34234aa46915cb04531216c1cc379"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
