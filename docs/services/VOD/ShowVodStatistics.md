# ShowVodStatistics

查询点播源站的统计数据，包括存储空间、转码时长。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/vod-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --end_time
    optional    string    query    结束时间，格式为yyyymmddhhmmss。
    - “start_time”、“end_time”均不存在时，“start_time”取当天零点，“end_time”取当前时间。
    - “start_time”不存在、“end_time”存在，请求非法。
    - “start_time”存在、“end_time”不存在，“end_time”取当前时间。
    - 只能查询最近三个月内的数据，且时间跨度不能超过31天。
    - 起始时间和结束时间会自动规整，起始时间规整为指定时间所在的整点时刻，结束时间规整为指定时间所在时间的下一小时整点时刻。
  --interval
    optional    integer    query    查询粒度间隔。
    
    取值如下：
    - 时间跨度1天：1小时、4小时、8小时，分别对应3600秒、14400秒和28800秒。
    - 时间跨度2~7天：1小时、4小时、8小时、1天，分别对应3600秒、14400秒、28800秒和86400秒。
    - 时间跨度8~31天：4小时、8小时、1天，分别对应14400秒、28800秒和86400秒。
    
    单位：秒。
    
    若不设置，默认取对应时间跨度的最小间隔。
  --start_time
    optional    string    query    起始时间，格式为yyyymmddhhmmss。
```

## 请求示例

1. 执行 `hcloud VOD ShowVodStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ShowVodStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "interval": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud VOD ShowVodStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  start_time
    string    统计起始时间。
  interval
    integer    统计间隔。
  sample_data.[N].storage
    number    存储空间。
    
    单位：GB。
  sample_data.[N].storage_warm
    number    低频存储空间。
    
    单位：GB。
  sample_data.[N].storage_cold
    number    归档存储空间。
    
    单位：GB。
  sample_data.[N].transcode
    integer    转码时长。
    
    单位：分钟。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interval": 3600,
  "sample_data": [
    {
      "storage": 0,
      "transcode": 0
    }
  ],
  "start_time": "20190528000000"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
