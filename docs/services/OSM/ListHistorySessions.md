# ListHistorySessions

查询堡垒机历史会话列

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/authorizations/{{authorization_id}}/authorization-details/{{authorization_detail_id}}/history-sessions`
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
  --authorization_detail_id
    required    integer    path    授权详情id
  --authorization_id
    required    string    path    授权id
  --group_id
    optional    string    query    华为云IAM组id，同组其他工单时，该id必传
  --limit
    optional    integer    query    查询限制条数
  --offset
    optional    integer    query    查询偏移量
```

## 请求示例

1. 执行 `hcloud OSM ListHistorySessions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListHistorySessions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "authorization_detail_id": 1,
    "authorization_id": "value"
  },
  "query": {
    "group_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud OSM ListHistorySessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数
  session_list.[N].duration
    string    会话时长，格式：hh:ii:ss
  session_list.[N].session_id
    integer    会话id
  session_list.[N].start_time
    string    会话开始时间
  session_list.[N].end_time
    string    会话结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "session_list": [
    {
      "duration": "string",
      "end_time": "string",
      "session_id": 0,
      "start_time": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
