# ListInstantQueryAomPromPost

该接口使用POST方法查询PromQL(Prometheus Query Language) 在特定时间点下的计算结果。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/aom/api/v1/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --query
    required    string    query    PromQL表达式(参考https://prometheus.io/docs/prometheus/latest/querying/basics/)。
  --time
    optional    string    query    指定用于计算 PromQL 的时间戳，(Unix时间戳格式，单位：秒）。
```

## 请求示例

```bash
hcloud AOM ListInstantQueryAomPromPost/v2 --cli-profile=profileName --project_id=value --query=value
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
          "clusterId": "00000000-0000-0000-0000-00000000",
          "hostID": "g947xcxh-2xcxc-xxx-xxcd-f6xxx85",
          "nameSpace": "default",
          "nodeIP": "1x6.1xx.0.xxx",
          "nodeName": "sdxx-jxxxgksi-axx"
        },
        "value": [
          16303810036,
          "0"
        ]
      },
      {
        "metric": {
          "__name__": "amm_node_status",
          "clusterId": "00000000-0000-0000-0000-00000000",
          "hostID": "dc1xxxf7e-b095-4e77-bxx-914dhlxxxbf7",
          "nameSpace": "default",
          "nodeIP": "1xx.1xx.0.xxx",
          "nodeName": "sds-jixxxsi-texxt"
        },
        "value": [
          1630381536,
          "0"
        ]
      }
    ],
    "resultType": "vector"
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
