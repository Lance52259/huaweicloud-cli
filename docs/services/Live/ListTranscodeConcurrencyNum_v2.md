# ListTranscodeConcurrencyNum

查询推流域名下的转码路数，根据输入时间点和时间粒度，返回转码路数。
最大查询跨度1天，最大查询周期90天，数据延迟5分钟。


- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/transcode/concurrency`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --publish_domains
    required    array<string>    query    推流域名列表，最多支持查询100个域名，多个域名以逗号分隔。
    
    若查询多个域名，则返回的是多个域名合并数据。
  --app
    optional    string    query    应用名称
  --end_time
    optional    string    query    结束时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期90天。
    
    若参数为空，默认为当前时间。结束时间需大于起始时间。
  --interval
    optional    integer    query    查询数据的时间粒度。支持60, 300（默认值）和3600秒。不传值时，使用默认值300秒。
  --start_time
    optional    string    query    起始时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期90天。
    
    若参数为空，默认查询1天数据。
```

## 请求示例

1. 执行 `hcloud Live ListTranscodeConcurrencyNum/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListTranscodeConcurrencyNum/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "end_time": "value",
    "interval": 1,
    "publish_domains": [
      "value1"
    ],
    "start_time": "value"
  }
}
```

```bash
hcloud Live ListTranscodeConcurrencyNum/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  data_list.[N].value
    integer    转码路数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "time": "2024-10-10T10:00:00Z",
      "value": 1000
    },
    {
      "time": "2024-10-10T10:00:00Z",
      "value": 1000
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: publish_domains"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
