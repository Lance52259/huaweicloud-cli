# ShowLogs

查询日志下载链接，支持查询30天内的日志信息。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/logs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    query    只支持单个域名，如：www.test1.com。
  --end_time
    optional    integer    query    查询结束时间（不包含结束时间），时间格式为整点毫秒时间戳，与开始时间的最大跨度为30天，此参数传空值时默认为开始时间加1天。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --page_number
    optional    integer    query    当前查询第几页，取值范围为1-65535。
  --page_size
    optional    integer    query    单页最大数量，取值范围为1-10000。
  --start_time
    optional    integer    query    查询开始时间，时间格式为整点毫秒时间戳，此参数传空值时默认为当天0点。
```

## 请求示例

1. 执行 `hcloud CDN ShowLogs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowLogs/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "page_number": 1,
    "page_size": 1,
    "start_time": 1
  }
}
```

```bash
hcloud CDN ShowLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  logs.[N].domain_name
    string    域名名称。
  logs.[N].start_time
    integer    查询起始时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  logs.[N].end_time
    integer    查询结束时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  logs.[N].name
    string    日志文件名字。
  logs.[N].size
    integer    文件大小(Byte)。
  logs.[N].link
    string    下载链接。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logs": [
    {
      "domain_name": "www.example.com",
      "end_time": 1502380500000,
      "link": "www.xxxx.web",
      "name": "www.xxxx.com-2017080315",
      "size": 4096,
      "start_time": 1498838400000
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
