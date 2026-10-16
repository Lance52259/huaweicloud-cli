# ListLiveSampleLogs

获取直播播放日志，基于域名以5分钟粒度进行打包，日志内容以 "|" 进行分隔。


- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/logs`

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
  --end_time
    required    string    query    查询结束时间，UTC时间：YYYY-MM-DDTHH:mm:ssZ，如北京时间2020年3月4日16点00分00秒可表示为2020-03-04T08:00:00Z。查询时间跨度不能大于7天。
  --play_domain
    required    string    query    播放域名。
  --start_time
    required    string    query    查询开始时间，UTC时间：YYYY-MM-DDTHH:mm:ssZ，如北京时间2020年3月4日16点00分00秒可表示为2020-03-04T08:00:00Z。仅支持查询最近3个月内的数据。
```

## 请求示例

1. 执行 `hcloud Live ListLiveSampleLogs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListLiveSampleLogs/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "play_domain": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud Live ListLiveSampleLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合查询条件的总条目数
  domain
    string    播放域名
  logs.[N].name
    string    日志文件名，打包文件名格式：{Domain}_{logStartTimeStamp}.log.gz
  logs.[N].url
    string    日志下载链接
  logs.[N].size
    integer    日志文件大小
  logs.[N].start_time
    string    日志文件中日志开始时间，北京时间
  logs.[N].end_time
    string    日志文件中日志结束时间，北京时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": "play.example.huawei.com",
  "logs": [
    {
      "end_time": "2020-03-04T16:04:59+08:00",
      "name": "play.example.huawei.com_20200304160000.log.gz",
      "size": 600,
      "start_time": "2020-03-04T16:00:00+08:00",
      "url": "https://xxxxxxxxx/play.example.huawei.com_20200304160000.log.gz"
    }
  ],
  "total": 1
}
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
