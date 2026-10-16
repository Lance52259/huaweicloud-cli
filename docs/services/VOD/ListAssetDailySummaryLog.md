# ListAssetDailySummaryLog

查询媒资日播放统计数据。

使用媒资日播放统计查询API前，需要先提交工单开通统计功能，才能触发统计任务。

支持查询最近一年的播放统计数据。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset/daily-summary`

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
    required    string    query    查询结束时间。仅支持查询一年内的数据，且一次查询的日期跨度不能超过90天。
    
    如果查询指定结束日期的数据，格式为：yyyyMMdd000000。
  --start_time
    required    string    query    查询开始时间。仅支持查询一年内的数据，且一次查询的日期跨度不能超过90天。
    
    如果查询指定开始日期的数据，格式为：yyyyMMdd000000。
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

1. 执行 `hcloud VOD ListAssetDailySummaryLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListAssetDailySummaryLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud VOD ListAssetDailySummaryLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    记录总数
  summary_results.[N].date
    string    播放日期，格式为：yyyyMMdd000000。
  summary_results.[N].link
    string    日播放统计数据文件的下载地址，有效期为12个小时。
    
    文件内容格式：[域名]\t[媒资ID]\t[日期]\t[播放流量]\t[播放次数]
    
    播放次数统计说明：
    - HLS文件：访问M3U8文件时会统计播放次数，访问TS文件时不会统计播放次数。
    - 其它文件：如MP4文件，当播放请求带有range且range的start参数不等于0时，不统计播放次数。其它情况下，会统计播放次数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "summary_results": [
    {
      "date": "20231201000000",
      "link": "http://cdn-log-user-bj4.obs.cn-north-4.myhuaweicloud.com:80/asset-play-summary/05a8aee14d8026a92fcdc018fe235c2c/20231201-asset-play-summary.gz?AccessKeyId=QXBNBGA2GW9EP2XXOYUN\u0026Expires=1701786544\u0026Signature=fJjkLLU1IBeTwANC0U0wUZuzd%2F8%3D"
    }
  ],
  "total": 1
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
