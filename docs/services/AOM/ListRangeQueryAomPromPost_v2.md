# ListRangeQueryAomPromPost

该接口使用POST方法查询PromQL(Prometheus Query Language)在一段时间返回内的计算结果。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/aom/api/v1/query_range`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end
    required    string    query    结束时间戳(Unix时间戳格式，单位：秒）。
  --query
    required    string    query    PromQL表达式(参考https://prometheus.io/docs/prometheus/latest/querying/basics/)。
  --start
    required    string    query    起始时间戳(Unix时间戳格式，单位：秒）。
  --step
    required    string    query    查询时间步长，时间区内每step秒执行一次。
```

## 请求示例

1. 执行 `hcloud AOM ListRangeQueryAomPromPost/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListRangeQueryAomPromPost/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end": "value",
    "query": "value",
    "start": "value",
    "step": "value"
  }
}
```

```bash
hcloud AOM ListRangeQueryAomPromPost/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应状态。
  data
    object    响应数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "result": [
      {
        "metric": {
          "__name__": "amm_node_status",
          "clusterId": "000000-0000-0000-0000-0000000",
          "hostID": "c9xxcb-2x6c-4h54-8fcd-f68xx85",
          "nameSpace": "default",
          "nodeIP": "1xx.1xx.0.1xx",
          "nodeName": "sis-xxn-amm"
        },
        "values": [
          [
            1630386780,
            "0"
          ],
          [
            1630388610,
            "0"
          ],
          [
            1630388625,
            "0"
          ]
        ]
      },
      {
        "metric": {
          "__name__": "amm_node_status",
          "clusterId": "00000000-0000-0000-0000-00000000",
          "hostID": "ec5xxxb-0xx8-4xxx-bxx-9ecxxf",
          "nameSpace": "default",
          "nodeIP": "1xx.168.0.1x",
          "nodeName": "fdx-ibxxst"
        },
        "values": [
          [
            1630388265,
            "0"
          ],
          [
            1630388280,
            "0"
          ],
          [
            1630388295,
            "0"
          ]
        ]
      }
    ],
    "resultType": "matrix"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "param is invalid.",
  "errorType": "bad_param",
  "status": "error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": "auth project_id not pass.",
  "errorType": "auth",
  "status": "error"
}
```
### 错误响应示例（HTTP 422）

```json
{
  "error": "expression can't be executed.",
  "errorType": "excution",
  "status": "error"
}
```
### 错误响应示例（HTTP 503）

```json
{
  "error": "query timed out in query execution.",
  "errorType": "timeout",
  "status": "error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
