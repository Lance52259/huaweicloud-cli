# CreateFlinkSqlJobGraph

生成flink SQL作业的静态流图

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/streaming/jobs/{{job_id}}/gen-graph`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DLI CreateFlinkSqlJobGraph --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateFlinkSqlJobGraph --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cu_number": 1,
    "flink_version": "value",
    "graph_type": "value",
    "job_type": "value",
    "manager_cu_number": 1,
    "operator_config": "value",
    "parallel_number": 1,
    "sql_body": "value",
    "static_estimator": true,
    "static_estimator_config": "value",
    "tm_cus": 1,
    "tm_slot_num": 1
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateFlinkSqlJobGraph --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "",
  "is_success": true,
  "message": "",
  "stream_graph": "{\n  \"nodes\" : [ {\n    \"id\" : 1,\n    \"operator_id\" : \"bc764cd8ddf7a0cff126f51c16239658\",\n    \"type\" : \"Source\",\n    \"contents\" : \"kafkaSource\",\n    \"parallelism\" : 1\n  }, {\n    \"id\" : 2,\n    \"operator_id\" : \"0a448493b4782967b150582570326227\",\n    \"type\" : \"select\",\n    \"contents\" : \"car_id, car_owner, car_brand, car_speed\",\n    \"parallelism\" : 1,\n    \"predecessors\" : [ {\n      \"id\" : 1\n    } ]\n  }, {\n    \"id\" : 4,\n    \"operator_id\" : \"6d2677a0ecc3fd8df0b72ec675edf8f4\",\n    \"type\" : \"Sink\",\n    \"contents\" : \"kafkaSink\",\n    \"parallelism\" : 1,\n    \"predecessors\" : [ {\n      \"id\" : 2\n    } ]\n  } ]\n}"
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
