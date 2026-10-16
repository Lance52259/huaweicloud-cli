# ListPlayDomainStreamInfo

查询播放域名下的监控数据，根据输入时间点，返回查询该时间点所有流的带宽、在线人数、协议。
返回的数据粒度为1分钟。
最大查询周期7天，数据延迟5分钟。


- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/stream/play-info`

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
  --time
    required    string    query    查询数据的时间点，精确到分钟。
    
    日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ，最大查询周期七天。
    
    时间必须为时间粒度整时刻点，如：2024-02-02T08:01:00Z。
  --play_domains
    optional    array<string>    query    播放域名列表，最多支持查询10个域名，多个域名以逗号分隔。
    
    如果不传入域名，则查询租户下所有播放域名的流数据。
```

## 请求示例

1. 执行 `hcloud Live ListPlayDomainStreamInfo/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListPlayDomainStreamInfo/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "play_domains": [
      "value1"
    ],
    "time": "value"
  }
}
```

```bash
hcloud Live ListPlayDomainStreamInfo/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  data_list.[N].play_domain
    string    播放域名
  data_list.[N].stream
    string    播放流名
  data_list.[N].protocol
    string    播放的协议，支持flv,hls,rtmp。
  data_list.[N].bandwidth
    integer    1分钟粒度的带宽值，单位为bps。
  data_list.[N].online
    integer    1分钟粒度的在线人数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "bandwidth": 1245,
      "online": 123,
      "play_domain": "play.example.com",
      "protocol": "hls",
      "stream": "test_stream_01"
    },
    {
      "bandwidth": 1025,
      "online": 60,
      "play_domain": "play.example.com",
      "protocol": "hls",
      "stream": "test_stream_02"
    },
    {
      "bandwidth": 3242,
      "online": 546,
      "play_domain": "play.example01.com",
      "protocol": "flv",
      "stream": "test_stream_03"
    }
  ],
  "time": "2024-06-06T08:00:00Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: domains"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
