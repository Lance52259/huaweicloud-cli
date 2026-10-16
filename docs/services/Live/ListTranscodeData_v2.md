# ListTranscodeData

查询直播域名每小时的转码时长数据。  最大查询跨度31天，最大查询周期90天。

- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/transcode`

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
  --end_time
    optional    string    query    结束时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为：YYYY-MM-DDThh:mm:ssZ。
    
    非整点时间按小时取整，若end_time为2020-08-18T08:20:40Z，则实际查询起始时间为2020-08-18T08:00:00Z。
    
    若参数为空，默认为当前时间。结束时间需大于起始时间。
  --publish_domain
    optional    string    query    推流域名。
  --start_time
    optional    string    query    起始时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为：YYYY-MM-DDThh:mm:ssZ。
    
    非整点时间按小时取整，若start_time为2020-08-18T07:20:40Z，则实际查询起始时间为2020-08-18T07:00:00Z。
    
    若start_time为空，则默认查询最近24小时数据。
  --stream
    optional    string    query    流名。
```

## 请求示例

1. 执行 `hcloud Live ListTranscodeData/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListTranscodeData/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "publish_domain": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

```bash
hcloud Live ListTranscodeData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  transcode_data_list.[N].spec_list.[N].type
    string    转码规格，格式是“编码格式_分辨率档位”（未开启高清低码）和“编码格式_PVC_分辨率档位”（开启高清低码）。
    
    其中编码格式包括H264、H265，分辨率档位包括：
    
    4K（3840 x 2160）及以下，2K（2560 x 1440）及以下，FHD（1920 x 1080）及以下，HD（1280 x 720）及以下，SD（640 x 480）及以下。
  transcode_data_list.[N].spec_list.[N].value
    number    采样时间点转码时长，单位为分钟，保留两位小数。
  transcode_data_list.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ 。
  summary_list.[N].type
    string    转码规格，格式是“编码格式_分辨率档位”（未开启高清低码）和“编码格式_PVC_分辨率档位”（开启高清低码）。
    
    其中编码格式包括H264、H265，分辨率档位包括：
    
    4K（3840 x 2160）及以下，2K（2560 x 1440）及以下，FHD（1920 x 1080）及以下，HD（1280 x 720）及以下，SD（640 x 480）及以下。
  summary_list.[N].value
    number    总转码时长，单位为分钟，保留两位小数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "summary_list": [
    {
      "type": "H265_PVC_SD",
      "value": 308.58
    },
    {
      "type": "H265_PVC_HD",
      "value": 264.73
    }
  ],
  "transcode_data_list": [
    {
      "spec_list": [
        {
          "type": "H265_PVC_SD",
          "value": 256.23
        },
        {
          "type": "H265_PVC_HD",
          "value": 128.41
        }
      ],
      "time": "2020-08-18T07:00:00Z"
    },
    {
      "spec_list": [
        {
          "type": "H265_PVC_SD",
          "value": 52.35
        },
        {
          "type": "H265_PVC_HD",
          "value": 136.32
        }
      ],
      "time": "2020-08-18T08:00:00Z"
    }
  ]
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
