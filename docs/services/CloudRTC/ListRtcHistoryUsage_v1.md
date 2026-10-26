# ListRtcHistoryUsage

查询过去的某一时间段内各种业务的用量数据

- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/history/usage`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息，与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app
    required    string    query    应用标识
  --end_date
    required    string    query    查询结束时间。UTC时间，格式：YYYY-MM-DD，如2020-04-23。
  --metric
    required    string    query    查询的数据类型
    - CommunicationDuration: 音视频通话时长;
    - TranscodeDuration：转码时长;
    - RecordDuration：录制时长;
  --start_date
    required    string    query    查询起始时间。UTC时间，格式：YYYY-MM-DD，如2020-04-23。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudRTC ListRtcHistoryUsage/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcHistoryUsage/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "end_date": "value",
    "metric": "value",
    "start_date": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudRTC ListRtcHistoryUsage/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  usage.[N].date
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为YYYY-MM-DD
  usage.[N].video_sd
    integer    标清视频时长，单位秒
  usage.[N].video_hd
    integer    高清视频时长，单位秒
  usage.[N].video_hdp
    integer    超高清视频时长，单位秒
  usage.[N].audio
    integer    音频时长，单位秒
  usage.[N].total_duration
    integer    音视频总时长，单位秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "usage": [
    {
      "audio": 1,
      "date": "2020-06-04T00:00:00Z",
      "total_duration": 4,
      "video_hd": 1,
      "video_hdp": 1,
      "video_sd": 1
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DATA.100011001",
  "error_msg": "Required String parameter 'app' is not present"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
