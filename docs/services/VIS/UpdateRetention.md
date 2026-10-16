# UpdateRetention

此接口用于更新视频转储信息。创建的视频流默认没有转储信息，即视频数据不会保存。更新转储信息后可以将视频流保存到指定的存储媒介，如OBS。后续用户可以从OBS上获取到转储的视频。

- 如果转储到OBS，在调用该API之前，需要您先授予VIS操作OBS的权限，授权操作只需要操作一次即可，后续转储无需再操作。授权方法如下：

   1. 登录视频接入服务控制台。

   2. 在"视频流管理"页面，找到您需要转储的已激活视频流，单击操作列的"开始转储"。

   3. 如果您之前没有OBS授权，则系统会提示您进行OBS授权，单击"同意授权"即可。

- 如果转储到OBS，最终生成的视频文件路径为
"/OBS路径/视频流名称/year/month/day/hour/startmin.sec_endmin.sec.flv，例如obs:path/to/video/streamName/2018/8/18/18/0000_0200.flv。"


- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/streams/{{stream_name}}/retention`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --stream_name
    required    string    path    视频流名称
  --timezone
    required    string    body    当地时区。格式为GMT+HH:00，如GMT+8:00表示东八区。转储时路径命名以该时区时间为准。
  --bucket
    optional    string    body    OBS桶名，当“store_type”为“obs”时必选。
  --format
    optional    string    body    视频流转储格式。
    - H264支持MP4和FLV
    - H265只支持MP4
    
    默认为FLV。
  --path
    optional    string    body    OBS目录，当“store_type”为“obs”时，该参数必选。该目录下的文件夹最多为N+2个，N为转储时长。
  --slice_in_minute
    optional    integer    body    分片长度，以分钟为单位。取值范围为1～60，默认为5。
  --state
    optional    string    body    转储状态。
    - ACTIVE：表示进行转储。
    - STOPPED：表示停止转储。
    
    默认为STOPPED。
  --store_type
    optional    string    body    视频转储位置，可为“obs”，即存储到云服务OBS上。第一次创建转储信息时必选，不区分大小写。
```

## 请求示例

1. 执行 `hcloud VIS UpdateRetention --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS UpdateRetention --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket": "value",
    "format": "value",
    "path": "value",
    "slice_in_minute": 1,
    "state": "value",
    "store_type": "value",
    "timezone": "value"
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud VIS UpdateRetention --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    处理成功时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0202",
  "error_msg": "The entered stream ID does not exist."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
