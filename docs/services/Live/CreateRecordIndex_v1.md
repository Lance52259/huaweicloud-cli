# CreateRecordIndex

Create Record Index

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/record/indexes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Live CreateRecordIndex/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateRecordIndex/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app": "live",
    "end_time": "2012-06-13T06:00:00Z",
    "object": "{publish_domain}/{app}/{stream}-{start_time}-{end_time}",
    "publish_domain": "push.example.com",
    "start_time": "2012-06-12T18:00:00Z",
    "stream": "stream-example"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live CreateRecordIndex/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
