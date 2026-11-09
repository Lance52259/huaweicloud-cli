# UpdateRecordRule

修改录制规则接口，如果规则修改后，修改后的规则对正在录制的流无效，对新的流有效。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/record/rules/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    规则ID，在创建成功规则后返回
  --app
    required    string    body    应用名，如需匹配任意应用则填写*。录制规则匹配的时候，优先精确app匹配，如果匹配不到，则匹配*
  --default_record_config.obs_addr.bucket
    required    string    body    OBS的bucket名称
  --default_record_config.obs_addr.location
    required    string    body    OBS Bucket所在RegionID
  --default_record_config.obs_addr.object
    required    string    body    OBS对象路径，遵守OBS Object定义。如果为空则保存到根目录
  --default_record_config.record_format.[N]
    required    array<string>    body    录制格式，当前支持：FLV，HLS，MP4三种格式，设置格式时必须使用大写字母
  --publish_domain
    required    string    body    直播推流域名
  --stream
    required    string    body    录制的流名，如需匹配任流名则填写*。录制规则匹配的时候，优先精确stream匹配，如果匹配不到，则匹配*
  --default_record_config.flv_config.record_cycle
    optional    integer    body    单位为秒，周期录制时长，最小1分钟，最大12小时。如果为0则整个流录制一个文件。
  --default_record_config.flv_config.record_max_duration_to_merge_file
    optional    integer    body    录制flv拼接时长，如果流中断超过该时间，则生成新文件。单位秒。如果为0表示流中断就生成新文件。默认为0。
  --default_record_config.flv_config.record_prefix
    optional    string    body    录制FLV文件含路径和文件名的前缀， 默认Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{file_start_time}
  --default_record_config.hls_config.record_cycle
    optional    integer    body    单位为秒，周期录制时长，最小1分钟（60秒），最大12小时。如果为0则整个流录制一个文件。
  --default_record_config.hls_config.record_max_duration_to_merge_file
    optional    integer    body    录制HLS文件拼接时长，如果流中断超过该时间，则生成新文件。单位秒。如果为0表示流中断就生成新文件，如果为-1则表示相同的流中断恢复后继续在30天内的前一个文件保存。默认为0。
  --default_record_config.hls_config.record_prefix
    optional    string    body    录制m3u8文件含路径和文件名的前缀， 默认Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{stream}_{file_start_time}
  --default_record_config.hls_config.record_slice_duration
    optional    integer    body    录制HLS时ts的切片时长，非必须，缺省为10，单位秒，最小2，最大60
  --default_record_config.hls_config.record_ts_prefix
    optional    string    body    录制ts文件名的前缀， 默认{file_start_time_unix}_{file_end_time_unix}_{ts_sequence_number}
  --default_record_config.mp4_config.record_cycle
    optional    integer    body    单位为秒，周期录制时长，最小1分钟，最大12小时。如果为0则整个流录制一个文件。
  --default_record_config.mp4_config.record_max_duration_to_merge_file
    optional    integer    body    录制mp4拼接时长，如果流中断超过该时间，则生成新文件。单位秒。如果为0表示流中断就生成新文件。默认为0。
  --default_record_config.mp4_config.record_prefix
    optional    string    body    录制文件含路径和文件名的前缀， 默认Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{file_start_time}
  --record_type
    optional    string    body    录制类型，包括：CONTINUOUS_RECORD，COMMAND_RECORD，PLAN_RECORD，ON_DEMAND_RECORD。默认CONTINUOUS_RECORD。
    - CONTINUOUS_RECORD：持续录制，在该规则类型配置后，只要有流到推送到录制系统，就触发录制。
    - COMMAND_RECORD：命令录制，在该规则类型配置后，在流推送到录制系统后，租户需要通过命令控制该流的录制开始和结束。
    - PLAN_RECORD：计划录制，在该规则类型配置后，推的流如果在计划录制的时间区间则触发录制。
    - ON_DEMAND_RECORD：按需录制，在该规则类型配置后，录制系统收到推流后，需要调用租户提供的接口查询录制规则，并根据规则录制。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live UpdateRecordRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live UpdateRecordRule/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app": "string",
    "default_record_config": {
      "flv_config": {
        "record_cycle": 0,
        "record_max_duration_to_merge_file": 0,
        "record_prefix": "string"
      },
      "hls_config": {
        "record_cycle": 0,
        "record_max_duration_to_merge_file": 0,
        "record_prefix": "string",
        "record_slice_duration": 0,
        "record_ts_prefix": "string"
      },
      "mp4_config": {
        "record_cycle": 0,
        "record_max_duration_to_merge_file": 0,
        "record_prefix": "string"
      },
      "obs_addr": {
        "bucket": "mybucket",
        "location": "cn-north-4",
        "object": "Record/"
      },
      "record_format": [
        {}
      ]
    },
    "publish_domain": "string",
    "record_type": "CONTINUOUS_RECORD",
    "stream": "string"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live UpdateRecordRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id，由服务端返回。创建或修改的时候不携带
  publish_domain
    string    直播推流域名
  app
    string    应用名，如果任意应用填写*。录制规则匹配的时候，优先精确app匹配，如果匹配不到，则匹配*
  stream
    string    录制的流名，如果任意流名则填写*。录制规则匹配的时候，优先精确stream匹配，如果匹配不到，则匹配*
  record_type
    string    录制类型，包括：CONTINUOUS_RECORD，COMMAND_RECORD，PLAN_RECORD, ON_DEMAND_RECORD。默认CONTINUOUS_RECORD。
    - CONTINUOUS_RECORD: 持续录制，在该规则类型配置后，只要有流到推送到录制系统，就触发录制。
    - COMMAND_RECORD: 命令录制，在该规则类型配置后，在流推送到录制系统后，租户需要通过命令控制该流的录制开始和结束。命令控制的接口参考/v1/{project_id}/record/control
    - PLAN_RECORD: 计划录制，在该规则类型配置后，推的流如果在计划录制的时间区间则触发录制。
    - ON_DEMAND_RECORD: 按需录制，在该规则类型配置后，录制系统收到推流后，需要调用租户提供的接口查询录制规则，并根据规则录制。租户提供的接口定义参考：/customer-record-ondemand-url
  default_record_config.record_format.[N]
    array<string>    录制格式，当前支持：FLV，HLS，MP4三种格式，设置格式时必须使用大写字母
  default_record_config.obs_addr.bucket
    string    OBS的bucket名称
  default_record_config.obs_addr.location
    string    OBS Bucket所在RegionID
  default_record_config.obs_addr.object
    string    OBS对象路径，遵守OBS Object定义。如果为空则保存到根目录
  default_record_config.hls_config.record_cycle
    integer    单位为秒，周期录制时长，最小1分钟（60秒），最大12小时。如果为0则整个流录制一个文件。
  default_record_config.hls_config.record_prefix
    string    录制m3u8文件含路径和文件名的前缀， 默认Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{stream}_{file_start_time}
  default_record_config.hls_config.record_ts_prefix
    string    录制ts文件名的前缀， 默认{file_start_time_unix}_{file_end_time_unix}_{ts_sequence_number}
  default_record_config.hls_config.record_slice_duration
    integer    录制HLS时ts的切片时长，非必须，缺省为10，单位秒，最小2，最大60
  default_record_config.hls_config.record_max_duration_to_merge_file
    integer    录制HLS文件拼接时长，如果流中断超过该时间，则生成新文件。单位秒。如果为0表示流中断就生成新文件，如果为-1则表示相同的流中断恢复后继续在30天内的前一个文件保存。默认为0。
  default_record_config.flv_config.record_cycle
    integer    单位为秒，周期录制时长，最小1分钟，最大12小时。如果为0则整个流录制一个文件。
  default_record_config.flv_config.record_prefix
    string    录制FLV文件含路径和文件名的前缀， 默认Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{file_start_time}
  default_record_config.flv_config.record_max_duration_to_merge_file
    integer    录制flv拼接时长，如果流中断超过该时间，则生成新文件。单位秒。如果为0表示流中断就生成新文件。默认为0。
  default_record_config.mp4_config.record_cycle
    integer    单位为秒，周期录制时长，最小1分钟，最大12小时。如果为0则整个流录制一个文件。
  default_record_config.mp4_config.record_prefix
    string    录制文件含路径和文件名的前缀， 默认Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{file_start_time}
  default_record_config.mp4_config.record_max_duration_to_merge_file
    integer    录制mp4拼接时长，如果流中断超过该时间，则生成新文件。单位秒。如果为0表示流中断就生成新文件。默认为0。
  create_time
    string    创建时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间。 在查询的时候返回
  update_time
    string    修改时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间。 在查询的时候返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
