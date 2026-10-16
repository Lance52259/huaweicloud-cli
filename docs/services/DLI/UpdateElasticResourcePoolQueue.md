# UpdateElasticResourcePoolQueue

设置弹性资源池指定队列的扩缩容策略信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/queues/{{queue_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --elastic_resource_pool_name
    required    string    path    弹性资源池名称
  --queue_name
    required    string    path    队列名称
  --queue_scaling_policies.[N].impact_start_time
    required    string    body    开始时间
  --queue_scaling_policies.[N].impact_stop_time
    required    string    body    结束时间
  --queue_scaling_policies.[N].max_cu
    required    integer    body    最大cu数量
  --queue_scaling_policies.[N].min_cu
    required    integer    body    最小cu数量
  --queue_scaling_policies.[N].priority
    required    integer    body    策略优先级1-100，100优先级最高
  --queue_scaling_policies.[N].inherit_elastic_resource_pool_max_cu
    optional    boolean    body    是否继承资源池最大CU
```

## 请求示例

1. 执行 `hcloud DLI UpdateElasticResourcePoolQueue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateElasticResourcePoolQueue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "queue_scaling_policies": [
      {
        "impact_start_time": "value",
        "impact_stop_time": "value",
        "inherit_elastic_resource_pool_max_cu": true,
        "max_cu": 1,
        "min_cu": 1,
        "priority": 1
      }
    ]
  },
  "path": {
    "elastic_resource_pool_name": "value",
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI UpdateElasticResourcePoolQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string"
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
