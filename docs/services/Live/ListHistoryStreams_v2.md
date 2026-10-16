# ListHistoryStreams

查询历史推流列表。

不能查询现推流。

最大查询跨度1天。


- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/history/streams`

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
  --domain
    required    array<string>    query    推流域名列表，最多支持查询100个域名，多个域名以逗号分隔。
    
    若查询多个域名，则返回的是多个域名合并数据。
  --app
    optional    string    query    应用名称。
  --end_time
    optional    string    query    结束时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
    
    若参数为空，默认为当前时间，最大查询跨度1天。结束时间需大于起始时间。
  --limit
    optional    integer    query    每页记录数。
    
    取值范围：[1,100]
    
    默认值：10。
  --offset
    optional    integer    query    分页编号，默认为0
  --start_time
    optional    string    query    起始时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天。
    
    若参数为空，默认查询1天数据。
  --stream
    optional    string    query    流名称。
```

## 请求示例

1. 执行 `hcloud Live ListHistoryStreams/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListHistoryStreams/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "domain": [
      "value1"
    ],
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "stream": "value"
  }
}
```

```bash
hcloud Live ListHistoryStreams/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  history_stream_list.[N].domain
    string    推流域名。
    
    -	type为0表主播推流域名。
    
    -	type为1表示第三方推流域名
  history_stream_list.[N].app
    string    应用名称。
  history_stream_list.[N].stream
    string    流名。
  history_stream_list.[N].type
    integer    推流类型，取值如下：
    
    -	0：表示主播推流
    
    -	1：表示第三方推流
  history_stream_list.[N].video_codec
    string    视频编码格式。
  history_stream_list.[N].audio_codec
    string    音频编码格式。
  history_stream_list.[N].client_ip
    string    主播ip。
  history_stream_list.[N].start_time
    string    采样开始时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  history_stream_list.[N].end_time
    string    采样结束时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  total
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "history_stream_list": [
    {
      "app": "live",
      "audio_codec": "AAC",
      "client_ip": "127.0.0.1",
      "domain": "example.huawei.com",
      "end_time": "2020-06-05T07:00:00Z",
      "start_time": "2020-06-04T07:00:00Z",
      "stream": "stream",
      "type": 0,
      "video_codec": "H264"
    }
  ],
  "total": 100
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: domain"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
