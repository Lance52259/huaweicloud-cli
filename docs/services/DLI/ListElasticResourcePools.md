# ListElasticResourcePools

查询所有弹性资源池

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/elastic-resource-pools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    默认为100
  --name
    optional    string    query    通过弹性资源池名称进行模糊匹配
  --offset
    optional    integer    query    默认为0
  --status
    optional    string    query    弹性资源池状态
  --tags
    optional    string    query    查询根据标签进行过滤。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListElasticResourcePools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListElasticResourcePools --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "tags": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListElasticResourcePools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数量
  elastic_resource_pools.[N].actual_cu
    integer    实际cu数量
  elastic_resource_pools.[N].charging_mode
    integer    计费类型
  elastic_resource_pools.[N].cidr_in_vpc
    string    子网
  elastic_resource_pools.[N].create_time
    integer    创建时间
  elastic_resource_pools.[N].current_cu
    integer    当前cu数量
  elastic_resource_pools.[N].description
    string    资源池描述
  elastic_resource_pools.[N].elastic_resource_pool_name
    string    资源池名称
  elastic_resource_pools.[N].enterprise_project_id
    string    企业项目ID
  elastic_resource_pools.[N].fail_reason
    string    创建失败原因
  elastic_resource_pools.[N].id
    integer    资源池id
  elastic_resource_pools.[N].ipv6_cidr_in_subnet
    string    IPv6子网网段
  elastic_resource_pools.[N].ipv6_enable
    boolean    是否启用IPv6
  elastic_resource_pools.[N].label.{*}
    string    弹性资源池属性字段。默认为标准版弹性资源池；{"spec":"basic"}标识基础版弹性资源池；{"billing_spec_code":"developer"}标识开发者弹性资源池。目前不支持其它属性设置。
  elastic_resource_pools.[N].manager
    string    弹性资源池类型
  elastic_resource_pools.[N].max_cu
    integer    最大cu数量
  elastic_resource_pools.[N].min_cu
    integer    最小cu数量
  elastic_resource_pools.[N].owner
    string    用户名
  elastic_resource_pools.[N].prepay_cu
    integer    预付费cu数量
  elastic_resource_pools.[N].queues.[N]
    array<string>    -
  elastic_resource_pools.[N].resource_id
    string    资源ID
  elastic_resource_pools.[N].status
    string    状态
  elastic_resource_pools.[N].update_time
    integer    更新时间
  is_success
    boolean    是否成功
  message
    string    消息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "elastic_resource_pools": [
    {
      "actual_cu": 0,
      "charging_mode": 1,
      "cidr_in_vpc": "172.16.0.0/12",
      "create_time": 1624366266826,
      "current_cu": 64,
      "description": "",
      "elastic_resource_pool_name": "elastic_pool_0622_10",
      "enterprise_project_id": "0",
      "fail_reason": "",
      "ipv6_cidr_in_subnet": "2001:db8:0:1::/64",
      "ipv6_enable": true,
      "max_cu": 0,
      "min_cu": 0,
      "owner": "ei_dlics_d00352431",
      "prepay_cu": 0,
      "resource_id": "ecc98d89-3fd1-4dec-b572-aa6e2ef82391",
      "status": "AVAILABLE"
    },
    {
      "actual_cu": 0,
      "charging_mode": 1,
      "cidr_in_vpc": "172.16.0.0/12",
      "create_time": 1624353878084,
      "description": "test",
      "elastic_resource_pool_name": "elastic_pool_0622_0",
      "enterprise_project_id": "0",
      "fail_reason": "",
      "ipv6_cidr_in_subnet": "2001:db8:0:1::/64",
      "ipv6_enable": true,
      "max_cu": 684,
      "min_cu": 0,
      "owner": "ei_dlics_d00352221",
      "prepay_cu": 0,
      "resource_id": "ecc98d89-3fd1-4dec-b572-aa6e2ef82391",
      "status": "AVAILABLE"
    }
  ],
  "is_success": true,
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Exception thrown in awaitResult: "
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
