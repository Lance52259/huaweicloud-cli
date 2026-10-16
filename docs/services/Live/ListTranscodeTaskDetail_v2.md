# ListTranscodeTaskDetail

查询流粒度转码明细，包含流名、模版、格式、时长。
最大查询跨度1天，最大查询周期14天。


- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/transcode/detail`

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
    required    string    query    推流域名。
  --end_time
    optional    string    query    结束时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期14天。
    
    若参数为空，默认为当前时间。结束时间需大于起始时间。
  --start_time
    optional    string    query    起始时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期14天。
    
    若参数为空，默认查询1天数据。
  --stream_name_list
    optional    array<string>    query    流名列表，以逗号分隔，最多支持查询100个流名。
    如果不传入流名，则查询域名下所有转码流的数据。
```

## 请求示例

1. 执行 `hcloud Live ListTranscodeTaskDetail/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListTranscodeTaskDetail/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "start_time": "value",
    "stream_name_list": [
      "value1"
    ]
  }
}
```

```bash
hcloud Live ListTranscodeTaskDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    推流域名
  start_time
    string    采样开始时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  end_time
    string    采样结束时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  transcode_detail_list.[N].stream_name
    string    流名
  transcode_detail_list.[N].template
    string    转码模板
  transcode_detail_list.[N].code_rate_format
    string    转码格式（H264/H265）
  transcode_detail_list.[N].duration
    integer    转码时长
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": "publish.example.***.com",
  "end_time": "2024-10-25T10:00:00Z",
  "start_time": "2024-10-24T10:00:00Z",
  "transcode_detail_list": [
    {
      "code_rate_format": "H264",
      "duration": 1000,
      "stream_name": "stream-xxxxxx_ld",
      "template": "ld"
    },
    {
      "code_rate_format": "H265",
      "duration": 1300,
      "stream_name": "stream-xxxxxx_hd5",
      "template": "hd5"
    }
  ]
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
