# ListSnapshotConfigs

查询直播截图配置接口

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stream/snapshot`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --domain
    required    string    query    域名
  --app_name
    optional    string    query    应用名称
  --limit
    optional    integer    query    每页记录数
    
    取值范围[1,100]
    
    默认值：10
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
  --page
    optional    integer    query    分页编号
  --size
    optional    integer    query    每页记录数，取值范围[1,100]
```

## 请求示例

1. 执行 `hcloud Live ListSnapshotConfigs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListSnapshotConfigs/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "limit": 1,
    "offset": 1,
    "page": 1,
    "size": 1
  }
}
```

```bash
hcloud Live ListSnapshotConfigs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条目数
  page
    integer    Page
  size
    integer    Size
  snapshot_config_list.[N].domain
    string    直播推流域名
  snapshot_config_list.[N].app_name
    string    应用名称
  snapshot_config_list.[N].auth_key
    string    回调鉴权密钥值
    
    长度范围：[32-128]
    
    若需要使用回调鉴权功能，请配置鉴权密钥，否则，留空即可。
  snapshot_config_list.[N].time_interval
    integer    截图频率
    
    取值范围：[5-3600]
    
    单位：秒
  snapshot_config_list.[N].object_write_mode
    integer    在OBS桶存储截图的方式：
     - 0：实时截图，以时间戳命名截图文件，保存所有截图文件到OBS桶。例：snapshot/{domain}/{app_name}/{stream_name}/{UnixTimestamp}.jpg
     - 1：覆盖截图，只保存最新的截图文件，新的截图会覆盖原来的截图文件。例：snapshot/{domain}/{app_name}/{stream_name}.jpg
  snapshot_config_list.[N].snapshot_mode
    string    **参数解释**：
    截图模式
    **约束限制**：
    不涉及
    **取值范围**：
      - keyframe：I帧截图只选取、保存符合要求的I帧。
      - nokeyframe：非I帧截图只选取、保存符合要求的非I帧。
      - random：随机截图交替选取、保存符合要求的I帧及非I帧。
    **默认取值**：
    keyframe
  snapshot_config_list.[N].obs_location.bucket
    string    OBS的bucket名称
  snapshot_config_list.[N].obs_location.location
    string    OBS Bucket所在的区域，且必须保持与使用的直播服务区域保持一致。
  snapshot_config_list.[N].obs_location.object
    string    OBS对象路径，遵守OSS Object定义
    - 当用于指示input时，需要指定到具体对象
    - 当用于指示output时，只需指定到转码结果期望存放的路径
  snapshot_config_list.[N].call_back_enable
    string    是否启用回调通知
    - on：启用。
    - off：不启用。
  snapshot_config_list.[N].call_back_url
    string    通知服务器地址，必须是合法的URL且携带协议，协议支持http和https。截图完成后直播服务会向此地址推送截图状态信息。
  snapshot_config_list.[N].call_back_area
    string    通知服务器区域。
    - mainland_china：表示中国大陆区域
    - outside_mainland_china：表示中国大陆以外区域
    
    为空则按默认处理。
  snapshot_config_list.[N].call_back_ssl_verify
    boolean    是否开启ssl校验服务服务端证书，仅当回调url使用https协议时有效
  snapshot_config_list.[N].call_back_ssl_ca
    string    客户端校验服务端的受信证书，call_back_ssl_verify为ture时必需
  snapshot_config_list.[N].image_object_format
    string    截图存储文件命名规则， 仅支持jpg格式
    包含
    - '{obs_object}' OBS存储路径，即obs_location.object的值 
    - '{domain}' 域名
    - '{app}' 应用名
    - '{stream}'  流名
    
    其中实时截图模式下 
    - '{unix_time}'  时间戳，秒
    - '{unix_time_milli}'  时间戳，毫秒
    - '{fmt_time_utc}'   格式化UTC时间, 格式：YYYYMMDDhhmmss, 如20060102070405
    - '{fmt_time_local}'  格式化本地时间, 格式：YYYYMMDDhhmmss，如20060102150405
    必选一个时间类型模板
  snapshot_config_list.[N].image_access_protocol
    string    截图存储文件访问协议， 仅支持http、https格式
  snapshot_config_list.[N].image_access_domain
    string    截图存储文件访问域名
  limit
    integer    每页记录数
  offset
    integer    偏移量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "offset": 0,
  "snapshot_config_list": [
    {
      "app_name": "live",
      "domain": "testsnapshot.huawei.com",
      "object_write_mode": 1,
      "obs_location": {
        "bucket": "obs-d95a",
        "location": "region1",
        "object": "test1/"
      },
      "time_interval": 5
    },
    {
      "app_name": "src",
      "domain": "testsnapshot.huawei.com",
      "object_write_mode": 1,
      "obs_location": {
        "bucket": "obs-d95a",
        "location": "region1",
        "object": "test2/"
      },
      "time_interval": 5
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
