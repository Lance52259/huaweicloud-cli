# ListElasticResourcePoolQueues

查询弹性资源池所属队列

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/queues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --elastic_resource_pool_name
    required    string    path    弹性资源池名称
  --limit
    optional    integer    query    默认为100
  --offset
    optional    integer    query    默认为0
  --queue_name
    optional    string    query    可以根据queueName进行过滤
```

## 请求示例

1. 执行 `hcloud DLI ListElasticResourcePoolQueues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListElasticResourcePoolQueues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "elastic_resource_pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI ListElasticResourcePoolQueues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "is_success": true,
  "message": "",
  "queues": [
    {
      "enterprise_project_id": "0",
      "queue_name": "lhm_sql",
      "queue_scaling_policies": [
        {
          "impact_start_time": "00:00",
          "impact_stop_time": "24:00",
          "inherit_elastic_resource_pool_max_cu": false,
          "max_cu": 16,
          "min_cu": 16,
          "priority": 50
        },
        {
          "impact_start_time": "00:00",
          "impact_stop_time": "12:00",
          "inherit_elastic_resource_pool_max_cu": false,
          "max_cu": 64,
          "min_cu": 32,
          "priority": 100
        },
        {
          "impact_start_time": "12:00",
          "impact_stop_time": "24:00",
          "inherit_elastic_resource_pool_max_cu": false,
          "max_cu": 32,
          "min_cu": 16,
          "priority": 50
        }
      ],
      "queue_type": "sql"
    }
  ]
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
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
