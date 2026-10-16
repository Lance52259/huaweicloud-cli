# ShowStreamPortrait

查询播放画像信息。  最大查询跨度1天，最大查询周期31天。
不统计协议为HLS的播放时长（play_duration）信息。

- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/stream-portraits`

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
  --play_domain
    required    string    query    播放域名。
  --time
    required    string    query    统计日期，日期格式按照ISO8601表示法，格式：YYYYMMDD，如20200904。可以查询过去31天的数据（不含当天）。
  --stream
    optional    string    query    流名。
```

## 请求示例

1. 执行 `hcloud Live ShowStreamPortrait/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ShowStreamPortrait/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "play_domain": "value",
    "stream": "value",
    "time": "value"
  }
}
```

```bash
hcloud Live ShowStreamPortrait/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stream_portraits.[N].time
    string    统计日期，日期格式按照ISO8601表示法，格式：YYYYMMDD，如20200904。统计该统计日期00:00-23:59时段的播放画像信息。
  stream_portraits.[N].flow
    integer    累计流量，单位为byte。
  stream_portraits.[N].play_duration
    integer    累计播放时长,单位为秒。
  stream_portraits.[N].request_count
    integer    累计请求次数。
  stream_portraits.[N].user_count
    integer    累计观看人数,根据IP去重。
  stream_portraits.[N].peak_user_count
    integer    峰值观看人数,flv/rtmp协议是统计Session会话ID，其它协议统计IP,1分钟的采样数据。
  stream_portraits.[N].peak_bandwidth
    integer    峰值带宽，单位bps,5分钟的采样数据。
  stream_portraits.[N].push_duration
    integer    累计直播(推流)时长,单位为秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "stream_portraits": [
    {
      "flow": 10,
      "peak_bandwidth": 10,
      "peak_user_count": 10,
      "play_duration": 10,
      "push_duration": 10,
      "request_count": 10,
      "time": 20200812,
      "user_count": 10
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: play_domain"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
