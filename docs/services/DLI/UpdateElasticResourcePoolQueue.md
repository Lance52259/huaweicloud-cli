# UpdateElasticResourcePoolQueue

设置弹性资源池指定队列的扩缩容策略信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/queues/{{queue_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DLI UpdateElasticResourcePoolQueue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateElasticResourcePoolQueue --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "queue_scaling_policies": [
      {
        "impact_start_time": "00:00",
        "impact_stop_time": "24:00",
        "inherit_elastic_resource_pool_max_cu": false,
        "max_cu": 32,
        "min_cu": 16,
        "priority": 50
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI UpdateElasticResourcePoolQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
