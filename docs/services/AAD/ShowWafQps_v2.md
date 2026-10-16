# ShowWafQps

查询CC攻击防护请求QPS

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/domains/waf-info/flow/request/peak`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domains
    optional    string    query    查询域名
  --end_time
    optional    string    query    结束时间（毫秒时间戳）
  --overseas_type
    optional    integer    query    防护区域，0-大陆，1-海外
  --recent
    optional    string    query    枚举值：yesterday,today,3days,1week,1month
    与开始结束时间不同时为空
  --start_time
    optional    string    query    开始时间（毫秒时间戳）
```

## 请求示例

1. 执行 `hcloud AAD ShowWafQps/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ShowWafQps/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domains": "value",
    "end_time": "value",
    "overseas_type": 1,
    "recent": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud AAD ShowWafQps/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  qps
    integer    qps
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "qps": 8
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
