# ListRecordContents

录制完成的内容查询

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/record/contents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --start_time
    required    string    query    开始时间,格式为：yyyy-mm-ddThh:mm:ssZ，UTC时间
  --app
    optional    string    query    流应用名称
  --end_time
    optional    string    query    结束时间，格式为：yyyy-mm-ddThh:mm:ssZ，UTC时间
  --limit
    optional    integer    query    每页记录数，取值范围[1,100]
  --offset
    optional    integer    query    分页编号，从0开始算
  --publish_domain
    optional    string    query    直播推流域名
  --record_type
    optional    string    query    录制类型，包括：CONTINUOUS_RECORD，COMMAND_RECORD。默认CONTINUOUS_RECORD。
    - CONTINUOUS_RECORD：持续录制，在该规则类型配置后，只要有流到推送到录制系统，就触发录制。
    - COMMAND_RECORD：命令录制，在该规则类型配置后，在流推送到录制系统后，租户需要通过命令控制该流的录制开始和结束。
  --stream
    optional    string    query    流名称
```

## 请求示例

1. 执行 `hcloud Live ListRecordContents/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListRecordContents/v1 --skeleton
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
    "limit": 1,
    "offset": 1,
    "publish_domain": "value",
    "record_type": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

```bash
hcloud Live ListRecordContents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果的总元素数量
  record_contents.[N].publish_domain
    string    直播推流域名
  record_contents.[N].file_name
    string    录制文件名
  record_contents.[N].app
    string    应用名
  record_contents.[N].stream
    string    录制的流名
  record_contents.[N].record_format
    string    录制格式flv，hls，mp4
  record_contents.[N].record_type
    string    录制类型，CONTINUOUS_RECORD，COMMAND_RECORD。默认CONTINUOUS_RECORD。
    - CONTINUOUS_RECORD：持续录制，在该规则类型配置后，只要有流到推送到录制系统，就触发录制。
    - COMMAND_RECORD：命令录制，在该规则类型配置后，在流推送到录制系统后，租户需要通过命令控制该流的录制开始和结束。
  record_contents.[N].obs_addr.bucket
    string    OBS的bucket名称
  record_contents.[N].obs_addr.location
    string    OBS Bucket所在RegionID
  record_contents.[N].obs_addr.object
    string    OBS对象路径，遵守OBS Object定义。如果为空则保存到根目录
  record_contents.[N].vod_info.asset_id
    string    VOD媒资id
  record_contents.[N].vod_info.play_url
    string    点播播放地址
  record_contents.[N].download_url
    string    OBS下载地址
  record_contents.[N].start_time
    string    录制开始时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间。对record_type为PLAN_RECORD有效
  record_contents.[N].end_time
    string    录制结束时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间。对record_type为PLAN_RECORD有效
  record_contents.[N].duration
    integer    该录制文件时长，单位为秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "record_contents": [
    {
      "app": "live",
      "download_url": "https://mybucket.obs.cn-north-6.myhuaweicloud.com/Record/publish.zb.huaweicloud.com/live/continuous_record/flv/publish.erf_zb_16_2020-05-20-01-18-42/2020-05-20-01-18-42.flv",
      "duration": 3588,
      "end_time": "2020-05-20T02:18:40Z",
      "file_name": "2020-05-20-01-18-42.flv",
      "obs_addr": {
        "bucket": "mybucket",
        "location": "cn-north-4",
        "object": "Record/publish.zb.huaweicloud.com/live/continuous_record/flv/publish.erf_zb_16_2020-05-20-01-18-42/2020-05-20-01-18-42.flv"
      },
      "publish_domain": "publish.lsb.huaweicloud.com",
      "record_format": "FLV",
      "record_type": "CONTINUOUS_RECORD",
      "start_time": "2020-05-20T01:18:27Z",
      "stream": "publish.erf_zb_16",
      "vod_info": {
        "asset_id": "7fead02b22271d73da75026267803948",
        "play_url": "https://myvod/record/7fead02b22271d73da75026267803948.flv"
      }
    }
  ],
  "total": 2520
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
