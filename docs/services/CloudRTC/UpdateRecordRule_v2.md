# UpdateRecordRule

调用此接口更新录制规则。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`PUT /v2/apps/{{app_id}}/record-rules/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app_id
    required    string    path    应用id
  --rule_id
    required    string    path    规则id
  --obs_addr.bucket
    required    string    body    OBS的bucket名称
  --obs_addr.location
    required    string    body    OBS Bucket所在RegionID
    - cn-north-4
  --obs_addr.project_id
    required    string    body    OBS Bucket所在Region的项目ID
  --record_formats.[N]
    required    array<string>    body    录制格式：支持HLS格式和MP4格式（HLS和MP4为大写）。
    
     - 若配置HLS则必须携带HLSRecordConfig参数
     - 若配置MP4则需要携带MP4RecordConfig
  --hls_config.record_cycle
    optional    integer    body    周期录制时长。
    
    取值范围：[60，43200]或者0，如果为0则整个流录制为一个文件。
    
    单位：秒。
  --hls_config.record_max_duration_to_merge_file
    optional    integer    body    录制HLS文件拼接时长，如果流中断超过该时间，则生成新文件。
    
    取值范围：[-1，300]，缺省为0。
    
    单位：秒。
    
    - 如果为0表示流中断就生成新文件。
    - 如果为-1则表示流中断恢复后追加到原来的文件中（相隔不超过30天）。
  --hls_config.record_prefix
    optional    string    body    录制m3u8文件含路径和文件名的前缀
    
    默认{app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    可自定义以下特殊变量：
    - {app_id}：应用id
    - {record_format}：录制格式
    - {stream}：流名
    - {file_start_time}：文件生成时间
  --hls_config.record_slice_duration
    optional    integer    body    录制HLS时ts的切片时长，非必填。
    
    取值范围：[2，60]，缺省为10。
    
    单位：秒。
  --mp4_config.record_cycle
    optional    integer    body    周期录制时长。
    
    取值范围：[60，10800]。
    
    单位：秒。
  --mp4_config.record_max_duration_to_merge_file
    optional    integer    body    录制MP4拼接时长，如果流中断超过该时间，则生成新文件。
    
    取值范围：[0，300]，缺省为0。
    
    单位：秒。
    
    如果为0表示流中断就生成新文件。
  --mp4_config.record_prefix
    optional    string    body    录制文件含路径和文件名的前缀。
    
    默认{app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    可自定义以下特殊变量：
    - {app_id}：应用id
    - {record_format}：录制格式
    - {stream}：流名
    - {file_start_time}：文件生成时间
  --obs_addr.object
    optional    string    body    OBS对象路径，遵守OBS Object定义。如果为空则保存到根目录
```

## 请求示例

1. 执行 `hcloud CloudRTC UpdateRecordRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC UpdateRecordRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "hls_config": {
      "record_cycle": 1,
      "record_max_duration_to_merge_file": 1,
      "record_prefix": "value",
      "record_slice_duration": 1
    },
    "mp4_config": {
      "record_cycle": 1,
      "record_max_duration_to_merge_file": 1,
      "record_prefix": "value"
    },
    "obs_addr": {
      "bucket": "value",
      "location": "value",
      "object": "value",
      "project_id": "value"
    },
    "record_formats": [
      {}
    ]
  },
  "path": {
    "app_id": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud CloudRTC UpdateRecordRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_id
    string    规则id，由服务端返回。创建或修改规则的时候不携带
  app_id
    string    应用id
  obs_addr.location
    string    OBS Bucket所在RegionID
    - cn-north-4
  obs_addr.project_id
    string    OBS Bucket所在Region的项目ID
  obs_addr.bucket
    string    OBS的bucket名称
  obs_addr.object
    string    OBS对象路径，遵守OBS Object定义。如果为空则保存到根目录
  record_formats.[N]
    array<string>    录制格式：HLS格式或者MP4格式
  hls_config.record_cycle
    integer    周期录制时长。
    
    取值范围：[60，43200]或者0，如果为0则整个流录制为一个文件。
    
    单位：秒。
  hls_config.record_prefix
    string    录制m3u8文件含路径和文件名的前缀
    
    默认{app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    可自定义以下特殊变量：
    - {app_id}：应用id
    - {record_format}：录制格式
    - {stream}：流名
    - {file_start_time}：文件生成时间
  hls_config.record_slice_duration
    integer    录制HLS时ts的切片时长，非必填。
    
    取值范围：[2，60]，缺省为10。
    
    单位：秒。
  hls_config.record_max_duration_to_merge_file
    integer    录制HLS文件拼接时长，如果流中断超过该时间，则生成新文件。
    
    取值范围：[-1，300]，缺省为0。
    
    单位：秒。
    
    - 如果为0表示流中断就生成新文件。
    - 如果为-1则表示流中断恢复后追加到原来的文件中（相隔不超过30天）。
  mp4_config.record_cycle
    integer    周期录制时长。
    
    取值范围：[60，10800]。
    
    单位：秒。
  mp4_config.record_prefix
    string    录制文件含路径和文件名的前缀。
    
    默认{app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    可自定义以下特殊变量：
    - {app_id}：应用id
    - {record_format}：录制格式
    - {stream}：流名
    - {file_start_time}：文件生成时间
  mp4_config.record_max_duration_to_merge_file
    integer    录制MP4拼接时长，如果流中断超过该时间，则生成新文件。
    
    取值范围：[0，300]，缺省为0。
    
    单位：秒。
    
    如果为0表示流中断就生成新文件。
  create_time
    string    创建时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  update_time
    string    更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "123456abc",
  "create_time": "2006-01-02T15:04:05.075Z",
  "mp4_config": {
    "record_cycle": 60,
    "record_max_duration_to_merge_file": 0
  },
  "obs_addr": {
    "bucket": "obsName",
    "location": "cn-north-4",
    "object": "Record/",
    "project_id": "ad7456ce8ef89adf567"
  },
  "record_formats": [
    "MP4"
  ],
  "rule_id": "456789abc",
  "update_time": "2006-01-02T15:04:05.075Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
