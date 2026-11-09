# ListExceptionMetrics

Exception Analyze Query Metrics New

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/metrics/{{instance_id}}/exception-analyze/query-metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --aggregation_mode
    required    string    body    聚合方式
  --end_time
    required    integer    body    结束时间（Unix timestamp，毫秒）
  --interval
    required    string    body    聚合粒度
  --metric_names.[N]
    required    array<string>    body    CES指标名列表
  --start_time
    required    integer    body    开始时间（Unix timestamp，毫秒）
  --engine_type
    optional    string    body    数据库引擎类型
  --node_id
    optional    string    body    节点ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListExceptionMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListExceptionMetrics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "aggregation_mode": "AVG",
    "end_time": 1764125285765,
    "engine_type": "mysql",
    "interval": "TIME_1S",
    "metric_names": [
      {}
    ],
    "node_id": "cdcf7dc01d554062abaff5f735506b9dno07",
    "start_time": 1764121685765
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListExceptionMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.[N].instance_id
    string    实例ID
  metrics.[N].name
    string    指标名
  metrics.[N].series.[N]
    array<number>    指标值列表
  metrics.[N].timestamps.[N]
    array<integer>    时间戳列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
