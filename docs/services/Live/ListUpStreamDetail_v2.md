# ListUpStreamDetail

查询CDN上行推流质量数据。

最大查询跨度1天，最大查询周期7天。

返回的CDN上行推流质量数据列表粒度为1分钟。


- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/up-stream/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息，与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app
    required    string    query    应用名。
  --publish_domain
    required    string    query    推流域名。
  --stream
    required    string    query    流名。
  --end_time
    optional    string    query    结束时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期1个月。
    
    若参数为空，默认为当前时间。结束时间需大于起始时间。
  --start_time
    optional    string    query    起始时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期1个月。
    
    若参数为空，默认查询最近1小时数据。
```

## 请求示例

1. 执行 `hcloud Live ListUpStreamDetail/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListUpStreamDetail/v2 --skeleton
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
    "publish_domain": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

```bash
hcloud Live ListUpStreamDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publish_domain
    string    推流域名
  app
    string    应用名
  stream
    string    流名
  data.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  data.[N].fps
    integer    帧率，单位为fps
  data.[N].rate
    integer    码率，单位为Kbps
  data.[N].delay
    integer    时延 单位ms
  data.[N].gop_duration
    integer    最近一次gop的时长 单位ms
  data.[N].last_video_pts
    integer    视频DTS 单位ms
  data.[N].last_audio_pts
    integer    音频DTS 单位ms
  data.[N].last_video_audio_pts_diff
    integer    音视频DTS差值 单位ms
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app": "stage",
  "data": [
    {
      "delay": 225,
      "fps": 29,
      "gop_duration": 1999,
      "last_audio_pts": 1224054,
      "last_video_audio_pts_diff": 0,
      "last_video_pts": 1224054,
      "rate": 8191,
      "time": "2020-04-23T07:00:00Z"
    },
    {
      "delay": 0,
      "fps": 28,
      "gop_duration": 0,
      "last_audio_pts": 10135125,
      "last_video_audio_pts_diff": 8,
      "last_video_pts": 10135133,
      "rate": 184,
      "time": "2020-04-23T07:00:00Z"
    }
  ],
  "publish_domain": "push-rtmp-l10-sg01.tiktokcdn.com",
  "stream": "stream-7159441965564594945"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: publish_domain"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
