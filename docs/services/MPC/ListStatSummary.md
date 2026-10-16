# ListStatSummary

查询最近一周，最近一月或者自定义时间段的“转码时长”，“调用转码API次数”。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/transcodings/summaries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --end_time
    required    string    query    结束时间。格式为yyyymmdd。必须是与时区无关的UTC时间。
  --start_time
    required    string    query    开始时间。格式为yyyymmdd。必须是与时区无关的UTC时间。
  --stat_type
    required    string    query    支持的参数类型
```

## 请求示例

1. 执行 `hcloud MPC ListStatSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListStatSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value",
    "stat_type": "value"
  }
}
```

```bash
hcloud MPC ListStatSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  summary.[N].value
    number    精确到小数点后两位。
  summary.[N].date
    string    日期,精确到天,格式样例：2018/03/01。
  total
    number    该指标的总值，精确到小数点后两位。
  stat_type
    string    统计类型。取值如下：
    - video_duration, 转码片源时长统计，单位：分钟。
    - remux_file_duration，转封装片源时长统计，单位：分钟。
    - transcode_task_number，转码次数统计，单位：次。
    - transcode_duration，转码耗时时长统计，单位：分钟。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "stat_type": "transcode_task_number",
  "summary": [
    {
      "date": "2022/11/25",
      "value": "2.0"
    },
    {
      "date": "2022/11/25",
      "value": "3.0"
    }
  ],
  "total": 5
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter, start_time cannot be greater than end_time."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
