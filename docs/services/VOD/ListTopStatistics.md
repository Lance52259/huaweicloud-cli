# ListTopStatistics

查询指定域名在指定日期播放次数排名Top 100的媒资统计数据。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/top-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --date
    required    string    query    查询日期，格式为yyyymmdd
    - date必须为昨天或之前的日期。
    - 最多只能查最近一个月内的数据。
  --domain
    required    string    query    查询域名，暂只支持查询单个或者全部域名。
    
    取值如下：
    - 单个加速域名，格式：example.test1.com。
    - ALL：表示查询名下全部域名。
```

## 请求示例

```bash
hcloud VOD ListTopStatistics --cli-profile=profileName --project_id=value --date=value --domain=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_urls.[N].value
    integer    总播放次数。
  top_urls.[N].asset_id
    string    媒资ID。
  top_urls.[N].title
    string    媒资名称。
  top_urls.[N].duration
    integer    媒资时长。
    
    单位：秒。
  top_urls.[N].duration_ms
    integer    视频时长，单位毫秒。
  top_urls.[N].size
    integer    媒资原始大小。
    
    单位：字节。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_urls": [
    {
      "asset_id": "548b6023bf2cc925bd64343f04ca0f88",
      "duration": 0,
      "duration_ms": 0,
      "size": 0,
      "title": "test",
      "value": 0
    }
  ]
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
