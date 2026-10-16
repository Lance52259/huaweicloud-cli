# ListQueryHttpCode

查询直播拉流HTTP状态码接口。  获取加速域名1分钟粒度的HTTP返回码  最大查询跨度不能超过24小时，最大查询周期7天。

- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/httpcodes`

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
  --play_domains
    required    array<string>    query    播放域名列表，最多支持查询100个域名，多个域名以逗号分隔。
  --code
    optional    array<string>    query    状态码。
  --end_time
    optional    string    query    结束时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。
    
    若参数为空，默认为当前时间。结束时间需大于起始时间。
    
    最大查询跨度1天，最大查询周期7天。
  --isp
    optional    array<string>    query    运营商列表，取值如下：
    - CMCC ：移动
    - CTCC ： 电信
    - CUCC ：联通
    - OTHER ：其他
    
    不填写查询所有运营商。
  --region
    optional    array<string>    query    区域列表。具体取值请参考[省份名称缩写](https://support.huaweicloud.com/api-live/live_03_0043.html)，不填写查询所有区域。
  --start_time
    optional    string    query    起始时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。若参数为空，默认查询最近1小时数据。
    
    最大查询跨度1天，最大查询周期7天。
```

## 请求示例

1. 执行 `hcloud Live ListQueryHttpCode/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListQueryHttpCode/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "code": [
      "value1"
    ],
    "end_time": "value",
    "isp": [
      "value1"
    ],
    "play_domains": [
      "value1"
    ],
    "region": [
      "value1"
    ],
    "start_time": "value"
  }
}
```

```bash
hcloud Live ListQueryHttpCode/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_series.[N].http_codes.[N].code
    integer    状态码
  data_series.[N].http_codes.[N].count
    integer    状态码出现次数
  data_series.[N].http_codes.[N].proportion
    number    状态码在对应时间点中的占比，保留4位小数。
  data_series.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ 。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_series": [
    {
      "http_codes": [
        {
          "code": 200,
          "count": 750,
          "proportion": 0.5211
        },
        {
          "code": 400,
          "count": 650,
          "proportion": 0.4789
        }
      ],
      "time": "2020-06-04T07:00:00Z"
    },
    {
      "http_codes": [
        {
          "code": 200,
          "count": 1000,
          "proportion": 1
        },
        {
          "code": 400,
          "count": 0,
          "proportion": 0
        }
      ],
      "time": "2020-06-04T07:01:00Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: play_domains"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
