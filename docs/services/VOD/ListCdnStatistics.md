# ListCdnStatistics

查询CDN的统计数据，包括流量、峰值带宽、请求总数、请求命中率、流量命中率。查询存在1小时误差。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/asset/cdn-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --domain
    required    string    query    域名列表，多个域名以逗号（半角）分隔。
    
    示例：example.test1.com,example.test2.com。
    
    ALL表示查询名下全部域名。一次最多查询20个域名。
  --end_time
    required    string    query    结束时间，格式为yyyymmddhhmmss。
    
    
    - interval为300时，end_time设置为整5分钟时刻点，如：20240601000000。
    
    
    - interval为3600时，end_time设置为整小时时刻点，如：20240601120000。
    
    
    - interval为86400时，end_time设置为东8区零点时刻点，如：20240601000000。
    
    
    - 只能查询最近三个月内的数据，且时间跨度不能超过31天。
  --start_time
    required    string    query    开始时间，格式为yyyymmddhhmmss。
    
    
    - interval为300时，end_time设置为整5分钟时刻点，如：20240601000000。
    
    
    - interval为3600时，end_time设置为整小时时刻点，如：20240601120000。
    
    
    - interval为86400时，end_time设置为东8区零点时刻点，如：20240601000000。
    
    
    - 只能查询最近三个月内的数据，且时间跨度不能超过31天。
  --stat_type
    required    string    query    统计数据类型。
    
    取值如下：
    - bw：CDN峰值带宽
    - flux：CDN流量
    - req_num：请求总数
    - req_hit_rate：请求命中率
    - flux_hit_rate：流量命中率
    - http_code_2xx 状态码汇总2xx
    - http_code_3xx 状态码汇总3xx
    - http_code_4xx 状态码汇总4xx
    - http_code_5xx 状态码汇总5xx
    
    每次只能查询一种统计数据。
  --interval
    optional    integer    query    查询粒度间隔。
    
    取值如下：
    - 300(5分钟)：最大查询跨度2天。
    - 3600(1小时)：最大查询跨度7天。
    - 86400(1天)：最大查询跨度31天，最少跨度为2天。
    
    单位：秒。
    
    若不设置，小于1天 300，大于1天小于7天3600，大于7天86400。
```

## 请求示例

1. 执行 `hcloud VOD ListCdnStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListCdnStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "interval": 1,
    "start_time": "value",
    "stat_type": "value"
  }
}
```

```bash
hcloud VOD ListCdnStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  start_time
    string    统计起始时间
  interval
    integer    采样时间间隔
  result.{*}.[N]
    array<integer>    cdn数据查询结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interval": 0,
  "result": {
    "{*}": [
      0
    ]
  },
  "start_time": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
