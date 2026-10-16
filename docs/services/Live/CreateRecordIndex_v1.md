# CreateRecordIndex

Create Record Index

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/record/indexes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app
    required    string    body    app名
  --end_time
    required    string    body    结束时间。格式为：YYYY-MM-DDTHH:mm:ssZ（UTC时间），开始时间与结束时间的间隔最大为12小时。结束时间不允许大于当前时间。
  --publish_domain
    required    string    body    推流域名
  --start_time
    required    string    body    开始时间。格式为：YYYY-MM-DDTHH:mm:ssZ（UTC时间），开始时间与结束时间的间隔最大为12小时。
  --stream
    required    string    body    流名
  --object
    optional    string    body    "m3u8文件在OBS中的储存路径。支持下列字符串的转义
      - {publish_domain}
      - {app}
      - {stream}
      - {start_time}
      - {end_time}
    其中{start_time},{end_time}为返回结果的实际时间。 默认值为Index/{publish_domain}/{app}/{stream}/{stream}-{start_time}-{end_time}"
```

## 请求示例

1. 执行 `hcloud Live CreateRecordIndex/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateRecordIndex/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app": "value",
    "end_time": "value",
    "object": "value",
    "publish_domain": "value",
    "start_time": "value",
    "stream": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live CreateRecordIndex/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  index_url
    string    索引文件地址
  publish_domain
    string    直播推流域名
  app
    string    应用名，如果任意应用填写*。录制规则匹配的时候，优先精确app匹配，如果匹配不到，则匹配*
  stream
    string    录制的流名，如果任意流名则填写*。录制规则匹配的时候，优先精确stream匹配，如果匹配不到，则匹配*
  start_time
    string    开始时间。格式为：yyyy-MM-ddTHH:mm:ssZ（UTC时间）。(实际视频的开始时间)
  end_time
    string    结束时间。格式为：yyyy-MM-ddTHH:mm:ssZ（UTC时间）。(实际视频的结束时间)
  duration
    integer    录制时长。单位：秒。
  width
    integer    视频宽。
  height
    integer    视频高。
  location
    string    OBS Bucket所在RegionID
  bucket
    string    桶名称
  object
    string    m3u8文件路径。默认Index/{publish_domain}/{app}/{stream}-{start_time}-{end_time}
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "参数校验失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
