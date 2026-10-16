# DownloadCases

工单导出

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/cases/export`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言环境，值为通用的语言描述字符串，比如zh-cn等，默认为zh-cn。
    
    会根据语言环境对应展示一些国际化的信息，比如工单类型名称等。
  --X-Site
    optional    integer    header    对接站点信息。
    
    0（中国站） 1（国际站），不填的话默认为0。
  --X-Time-Zone
    optional    string    header    环境时区，值为通用的时区描述字符串，比如GMT+8等，默认为GMT+8。
    
    涉及时间的数据会根据环境时区处理。
  --language
    required    string    query    语言
  --timezone
    required    string    query    时区
  --customer_id
    optional    string    query    用户id
  --incident_id
    optional    string    query    工单id
  --limit
    optional    integer    query    查询数量
  --offset
    optional    integer    query    查询偏移量
  --query_end_time
    optional    string    query    查询结束时间
  --query_start_time
    optional    string    query    查询开始时间
  --search_key
    optional    string    query    搜索关键字
  --status
    optional    integer    query    状态
    0：待受理
    1：处理中
    2：待确认结果
    3：已完成
    4：已撤销
    12：无效
    17： 待反馈
  --sub_customer_id
    optional    string    query    子用户id
  --tenant_source_id_list
    optional    array<string>    query    来源id
  --x_customer_name
    optional    string    query    子用户名称
```

## 请求示例

1. 执行 `hcloud OSM DownloadCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM DownloadCases --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "customer_id": "value",
    "incident_id": "value",
    "language": "value",
    "limit": 1,
    "offset": 1,
    "query_end_time": "value",
    "query_start_time": "value",
    "search_key": "value",
    "status": 1,
    "sub_customer_id": "value",
    "tenant_source_id_list": [
      "value1"
    ],
    "timezone": "value",
    "x_customer_name": "value"
  }
}
```

```bash
hcloud OSM DownloadCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
