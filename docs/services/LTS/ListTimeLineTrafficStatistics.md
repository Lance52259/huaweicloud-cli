# ListTimeLineTrafficStatistics

按时间段统计查询资源

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/lts/timeline-traffic-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --timezone
    required    string    query    时区
  --end_time
    required    integer    body    结束时间时间戳，毫秒时间
  --period
    required    integer    body    查询时间间隔，单位为小时，范围为1-24
  --resource_type
    required    string    body    资源类型，log_group / log_stream / tenant
  --search_type
    required    string    body    查询流量类型值为：write，index，storage,basicTransfer，seniorTransfer
  --start_time
    required    integer    body    开始时间时间戳，毫秒时间，最多支持30天范围内的查询
  --resource_id
    optional    string    body    资源ID
```

## 请求示例

1. 执行 `hcloud LTS ListTimeLineTrafficStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListTimeLineTrafficStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": 1,
    "period": 1,
    "resource_id": "value",
    "resource_type": "value",
    "search_type": "value",
    "start_time": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "timezone": "value"
  }
}
```

```bash
hcloud LTS ListTimeLineTrafficStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "timestamp": 1669046400000,
      "value": 82485944.2
    },
    {
      "timestamp": 1669071600000,
      "value": 0
    },
    {
      "timestamp": 1669161600000,
      "value": 90689574.2
    },
    {
      "timestamp": 1669215600000,
      "value": 88152481.6
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "LTS.0009",
  "errorMessage": "resource_id must not be empty"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errorCode": "LTS.0203",
  "errorMessage": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
