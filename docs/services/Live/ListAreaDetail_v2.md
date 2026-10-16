# ListAreaDetail

查询直播全球区域维度的详细数据接口。

如果不传入域名，则查询租户下所有播放域名的详细数据。

当查询租户级别数据时，参数app、stream不生效。

最大查询跨度1天，最大查询周期90天。

支持查询当天，当前数据延时少于5分钟。


- 云服务：Live（Live）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/stats/area/detail`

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
  --area
    required    array<string>    query    需查询的计费大区，取值如下：
    - CN：中国内地。
    - AP1：亚太1区。
    - AP2：亚太2区。
    - AP3：亚太3区。
    - MEAA：中东非洲。
    - SA：南美。
    - EU：欧洲。
    - ALL：全部。
    
    中国内地返回结果为省份/直辖市的中文名称，比如：广东、上海；
    海外大区与地区/国家的对应关系请参考[地区/国家代码对照表](https://support.huaweicloud.com/api-live/live_03_0049.html)。
  --end_time
    required    string    query    查询结束时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期90天。
  --metric
    required    string    query    指标，取值如下：
    - bandwidth：带宽
    - traffic：流量
    - player：观众数
  --start_time
    required    string    query    查询起始时间。日期格式按照ISO8601表示法，并使用UTC时间。
    
    格式为：YYYY-MM-DDThh:mm:ssZ。最大查询跨度1天，最大查询周期90天。
  --app
    optional    string    query    需查询的app。
  --interval
    optional    integer    query    查询数据的时间粒度。支持300（默认值）、3600和86400秒。若参数为空，则默认为300秒。
    
    注意，若metric的值为player（观众数），则interval填入的值不起效果，查询粒度interval默认为60秒。
  --isp
    optional    array<string>    query    运营商列表，取值如下：
    - CMCC：移动
    - CTCC：电信
    - CUCC：联通
    - OTHER：其他
    
    若参数为空，则查询所有运营商。
  --play_domains
    optional    array<string>    query    需查询的播放域名列表，最多支持查询100个域名。
  --protocol
    optional    string    query    请求协议，取值如下：
    - flv
    - hls
  --stream
    optional    string    query    流名称。
```

## 请求示例

1. 执行 `hcloud Live ListAreaDetail/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListAreaDetail/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "area": [
      "value1"
    ],
    "end_time": "value",
    "interval": 1,
    "isp": [
      "value1"
    ],
    "metric": "value",
    "play_domains": [
      "value1"
    ],
    "protocol": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

```bash
hcloud Live ListAreaDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].area
    string    各个计费大区名称，例如CN
  data_list.[N].summary.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为YYYY-MM-DDThh:mm:ssZ
  data_list.[N].summary.[N].value
    integer    当前时间返回指定指标的值
  data_list.[N].detail.[N].name
    string    各个大区下的具体省份、区域、国家的名称。
    
    中国内地返回结果为省份/直辖市的中文名称，比如：广东、上海；
    海外大区下的地区/国家对应关系请参考[地区/国家代码对照表](https://support.huaweicloud.com/api-live/live_03_0049.html)。
  data_list.[N].detail.[N].data.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为YYYY-MM-DDThh:mm:ssZ
  data_list.[N].detail.[N].data.[N].value
    integer    当前时间返回指定指标的值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "area": "AP2",
      "detail": [
        {
          "data": [
            {
              "time": "2021-12-20T07:00:00Z",
              "value": 223
            },
            {
              "time": "2021-12-20T09:05:00Z",
              "value": 123
            }
          ],
          "name": "TH"
        },
        {
          "data": [
            {
              "time": "2021-12-20T07:00:00Z",
              "value": 123
            },
            {
              "time": "2021-12-20T09:05:00Z",
              "value": 223
            }
          ],
          "name": "PH"
        }
      ],
      "summary": [
        {
          "time": "2021-12-20T07:00:00Z",
          "value": 323
        },
        {
          "time": "2021-12-20T09:05:00Z",
          "value": 325
        }
      ]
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
