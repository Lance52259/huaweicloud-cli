# CreateFlinkSqlJobGraph

生成flink SQL作业的静态流图

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/streaming/jobs/{{job_id}}/gen-graph`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    -
  --sql_body
    required    string    body    SQL
  --cu_number
    optional    integer    body    CU总数
  --flink_version
    optional    string    body    Flink版本。当前只支持1.10和1.12。
  --graph_type
    optional    string    body    流图类型。当前支持以下两种流图类型。 简化流图：simple_graph 静态流图：job_graph。
  --job_type
    optional    string    body    作业类型
  --manager_cu_number
    optional    integer    body    管理单元CU数量
  --operator_config
    optional    string    body    算子的配置
  --parallel_number
    optional    integer    body    最大并行度
  --static_estimator
    optional    boolean    body    是否静态资源预估
  --static_estimator_config
    optional    string    body    每个算子的流量/命中率配置，json格式的字符串。
  --tm_cus
    optional    integer    body    单个taskManagerCU数量
  --tm_slot_num
    optional    integer    body    单个taskManager Slot数量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateFlinkSqlJobGraph --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateFlinkSqlJobGraph --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cu_number": 0,
    "flink_version": 1.1,
    "graph_type": "simple_graph",
    "job_type": "string",
    "manager_cu_number": 0,
    "operator_config": "string",
    "parallel_number": 0,
    "sql_body": "string",
    "static_estimator": true,
    "static_estimator_config": "string",
    "tm_cus": 0,
    "tm_slot_num": 0
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateFlinkSqlJobGraph --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    -
  is_success
    boolean    -
  message
    string    -
  stream_graph
    string    静态流图的描述信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "",
  "is_success": true,
  "message": "",
  "stream_graph": "{\n  \"nodes\" : [ { \"id\" : 1, \"operator_id\" : \"bc764cd8ddf7a0cff126f51c16239658\", \"type\" : \"Source\", \"contents\" : \"kafkaSource\", \"parallelism\" : 1 }, { \"id\" : 2, \"operator_id\" : \"0a448493b4782967b150582570326227\", \"type\" : \"select\", \"contents\" : \"car_id, car_owner, car_brand, car_speed\", \"parallelism\" : 1, \"predecessors\" : [ { \"id\" : 1 } ] }, { \"id\" : 4, \"operator_id\" : \"6d2677a0ecc3fd8df0b72ec675edf8f4\", \"type\" : \"Sink\", \"contents\" : \"kafkaSink\", \"parallelism\" : 1, \"predecessors\" : [ { \"id\" : 2 } ] } ]\n}"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "JK.1001",
  "error_msg": "Failed to get stream graph:Sql validate error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
