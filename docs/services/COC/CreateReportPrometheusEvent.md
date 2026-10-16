# CreateReportPrometheusEvent

Prometheus事件接入

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/event/prometheus/{{integration_key}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --integration_key
    required    string    path    集成ID
  --{*}
    optional    object    body    -
```

## 请求示例

1. 执行 `hcloud COC CreateReportPrometheusEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateReportPrometheusEvent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "{*}": "value"
  },
  "path": {
    "integration_key": "value"
  }
}
```

```bash
hcloud COC CreateReportPrometheusEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
