# ShowUpBandwidth

查询上行带宽数据。  最大查询跨度31天，最大查询周期1年。

- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/up-bandwidth/detail`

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
    required    array<string>    query    推流域名列表，最多支持查询100个域名，多个域名以逗号分隔，若查询多个域名，则返回的是多个域名合并数据。
  --app
    optional    string    query    应用名称。
  --end_time
    optional    string    query    结束时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
    
    若参数为空，默认为当前时间，最大查询跨度31天，最大查询周期1年。结束时间需大于起始时间。
  --interval
    optional    integer    query    查询数据的时间粒度。支持300（默认值），3600和86400秒。不传值时，使用默认值300秒。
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
    
    格式为：YYYY-MM-DDThh:mm:ssZ。 最大查询跨度31天，最大查询周期1年。
    
    若参数为空，默认查询7天数据。
  --stream
    optional    string    query    流名。
  --type
    optional    string    query    类型：
    - RELAY：转推
    不填默认查询推流
```

## 请求示例

1. 执行 `hcloud Live ShowUpBandwidth/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ShowUpBandwidth/v2 --skeleton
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
    "isp": [
      "value1"
    ],
    "publish_domains": [
      "value1"
    ],
    "region": [
      "value1"
    ],
    "start_time": "value",
    "stream": "value",
    "type": "value"
  }
}
```

```bash
hcloud Live ShowUpBandwidth/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].value
    integer    带宽值，单位为bps。
  data_list.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。 格式为：YYYY-MM-DDThh:mm:ssZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "time": "2020-06-04T07:00:00Z",
      "value": 0
    },
    {
      "time": "2020-06-04T07:05:00Z",
      "value": 325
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
