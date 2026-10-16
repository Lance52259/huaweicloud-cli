# ListSingleStreamBitrate

查询推流监控码率数据接口。

最大查询跨度1天，最大查询周期1个月。

返回的码率数据列表粒度为1秒钟。


- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/stream/bitrate`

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
  --app
    required    string    query    App名。
  --domain
    required    string    query    推流域名。
  --stream
    required    string    query    流名。
  --end_time
    optional    string    query    结束时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为：YYYY-MM-DDThh:mm:ssZ。
    
    若参数为空，默认为当前时间。结束时间需大于起始时间。
  --start_time
    optional    string    query    起始时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期1个月。
    
    若参数为空，默认查询最近1小时数据。
  --type
    optional    string    query    数据类型，取值如下：
     - VIDEO ：视频码率
     - AUDIO ：音频码率
    
     不填写默认查询视频码率的数据。
```

## 请求示例

1. 执行 `hcloud Live ListSingleStreamBitrate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListSingleStreamBitrate/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "domain": "value",
    "end_time": "value",
    "start_time": "value",
    "stream": "value",
    "type": "value"
  }
}
```

```bash
hcloud Live ListSingleStreamBitrate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bitrate_info_list.[N].publish_domain
    string    域名。
  bitrate_info_list.[N].app
    string    应用名称。
  bitrate_info_list.[N].stream
    string    流名。
  bitrate_info_list.[N].start_time
    string    采样开始时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  bitrate_info_list.[N].end_time
    string    采样结束时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
  bitrate_info_list.[N].data_list.[N]
    array<integer>    码率信息列表，单位为Kbps。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bitrate_info_list": [
    {
      "app": "app",
      "data_list": [
        100,
        200
      ],
      "end_time": "2020-06-05T07:00:00Z",
      "publish_domain": "example.huawei.com",
      "start_time": "2020-06-04T07:00:00Z",
      "stream": "stream"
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
