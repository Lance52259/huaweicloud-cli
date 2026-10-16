# ListElasticResourcePools

查询所有弹性资源池

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/elastic-resource-pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DLI ListElasticResourcePools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListElasticResourcePools --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud DLI ListElasticResourcePools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
