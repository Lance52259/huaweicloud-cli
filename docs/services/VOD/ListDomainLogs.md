# ListDomainLogs

查询指定点播域名某段时间内在CDN的相关日志。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/vod/cdn/logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --domain_name
    required    string    query    加速域名，参考格式：www.test1.com。
  --query_date
    required    string    query    查询开始时间，格式为yyyyMMddHHmmss。
    - 查询结果为开始时间之后24小时内的日志数据
    - 只能查最近一个月内的数据
  --page_number
    optional    integer    query    当前页数。
  --page_size
    optional    integer    query    每页显示日志数量。
```

## 请求示例

1. 执行 `hcloud VOD ListDomainLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListDomainLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain_name": "value",
    "page_number": 1,
    "page_size": 1,
    "query_date": "value"
  }
}
```

```bash
hcloud VOD ListDomainLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    日志总数。
  logs.[N].domain_name
    string    域名名称。
  logs.[N].start_time
    string    查询起始时间。
  logs.[N].end_time
    string    查询结束时间。
  logs.[N].name
    string    日志名称。
  logs.[N].size
    integer    日志大小。
    
    单位：byte。
  logs.[N].link
    string    日志下载链接,日志文件[参数说明](https://support.huaweicloud.com/usermanual-cdn/zh-cn_topic_0073337424.html)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logs": [
    {
      "domain_name": "1866.cdn-vod.huaweicloud.com",
      "end_time": "2021-12-24 00:00:00",
      "link": "http://cdn-log-user-bj4.obs.cn-north-4.myhuaweicloud.com:80/mainland/20211223/23/2021122323-1866.cdn-vod.huaweicloud.com-cn.gz?AccessKeyId=AOV5GWALBMNTLIYDEQLV\u0026Expires=1641433717\u0026response-content-disposition=attachment%3Bfilename%3D%222021122323-1866.cdn-vod.huaweicloud.com-cn.gz%22\u0026Signature=1wRf15485Ftde423huRbqdBaFhA%3D",
      "name": "2021122323-1866.cdn-vod.huaweicloud.com-cn.gz",
      "size": 225,
      "start_time": "2021-12-23 23:00:00"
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
