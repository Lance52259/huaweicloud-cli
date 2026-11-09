# CreateSnapshotConfig

创建直播截图配置接口

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/stream/snapshot`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --app_name
    required    string    body    应用名称
  --domain
    required    string    body    直播推流域名
  --object_write_mode
    required    integer    body    在OBS桶存储截图的方式：
     - 0：实时截图，以时间戳命名截图文件，保存所有截图文件到OBS桶。例：snapshot/{domain}/{app_name}/{stream_name}/{UnixTimestamp}.jpg
     - 1：覆盖截图，只保存最新的截图文件，新的截图会覆盖原来的截图文件。例：snapshot/{domain}/{app_name}/{stream_name}.jpg
  --obs_location.bucket
    required    string    body    OBS的bucket名称
  --obs_location.location
    required    string    body    OBS Bucket所在的区域，且必须保持与使用的直播服务区域保持一致。
  --time_interval
    required    integer    body    截图频率
    
    取值范围：[5-3600]
    
    单位：秒
  --auth_key
    optional    string    body    回调鉴权密钥值
    
    长度范围：[32-128]
    
    若需要使用回调鉴权功能，请配置鉴权密钥，否则，留空即可。
  --call_back_area
    optional    string    body    通知服务器区域。
    - mainland_china：表示中国大陆区域
    - outside_mainland_china：表示中国大陆以外区域
    
    为空则按默认处理。
  --call_back_enable
    optional    string    body    是否启用回调通知
    - on：启用。
    - off：不启用。
  --call_back_ssl_ca
    optional    string    body    客户端校验服务端的受信证书，call_back_ssl_verify为ture时必需
  --call_back_ssl_verify
    optional    boolean    body    是否开启ssl校验服务服务端证书，仅当回调url使用https协议时有效
  --call_back_url
    optional    string    body    通知服务器地址，必须是合法的URL且携带协议，协议支持http和https。截图完成后直播服务会向此地址推送截图状态信息。
  --image_access_domain
    optional    string    body    截图存储文件访问域名
  --image_access_protocol
    optional    string    body    截图存储文件访问协议， 仅支持http、https格式
  --image_object_format
    optional    string    body    截图存储文件命名规则， 仅支持jpg格式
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
  --obs_location.object
    optional    string    body    OBS对象路径，遵守OSS Object定义
    - 当用于指示input时，需要指定到具体对象
    - 当用于指示output时，只需指定到转码结果期望存放的路径
  --snapshot_mode
    optional    string    body    **参数解释**：
    截图模式
    **约束限制**：
    不涉及
    **取值范围**：
      - keyframe：I帧截图只选取、保存符合要求的I帧。
      - nokeyframe：非I帧截图只选取、保存符合要求的非I帧。
      - random：随机截图交替选取、保存符合要求的I帧及非I帧。
    **默认取值**：
    keyframe
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live CreateSnapshotConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateSnapshotConfig/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "string",
    "auth_key": "string",
    "call_back_area": "mainland_china",
    "call_back_enable": "on",
    "call_back_ssl_ca": "-----BEGIN CERTIFICATE-----\\r\\nMIID....\\r\\n-----END CERTIFICATE-----",
    "call_back_ssl_verify": true,
    "call_back_url": "http://xxx.com/notify",
    "domain": "string",
    "image_access_domain": "string",
    "image_access_protocol": "http",
    "image_object_format": "{{.obs_object}}snapshot/{{.domain}}/{{.app}}/{{.stream}}.jpg",
    "object_write_mode": 0,
    "obs_location": {
      "bucket": "string",
      "location": "string",
      "object": "string"
    },
    "snapshot_mode": "keyframe",
    "time_interval": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live CreateSnapshotConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
