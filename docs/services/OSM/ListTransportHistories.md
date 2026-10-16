# ListTransportHistories

查询堡垒机文件传输记录

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/authorizations/{{authorization_id}}/authorization-details/{{authorization_detail_id}}/sessions/{{session_id}}/operation-file-logs`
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
  --session_id
    required    integer    path    会话id
  --group_id
    optional    string    query    华为云IAM组id，同组其他工单时，该id必传
  --limit
    optional    integer    query    查询限制条数
  --offset
    optional    integer    query    查询偏移量
  --sort
    optional    integer    query    1：按操作时间升序； 0：按操作时间降序；默认0
```

## 请求示例

1. 执行 `hcloud OSM ListTransportHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListTransportHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "authorization_detail_id": 1,
    "authorization_id": "value",
    "session_id": 1
  },
  "query": {
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "sort": 1
  }
}
```

```bash
hcloud OSM ListTransportHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  file_ops_list.[N].duration
    string    传输时间 格式：hh:ii:ss
  file_ops_list.[N].operate_time
    string    操作时间
  file_ops_list.[N].operate_type
    string    操作类型
  file_ops_list.[N].file_name
    string    文件名
  file_ops_list.[N].from_path
    string    来源路径
  file_ops_list.[N].to_path
    string    目标路径
  file_ops_list.[N].file_size
    string    文件大小，多少k，多少M，多少G。
  file_ops_list.[N].oper_result
    string    操作结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_ops_list": [
    {
      "duration": "string",
      "file_name": "string",
      "file_size": "string",
      "from_path": "string",
      "oper_result": "string",
      "operate_time": "string",
      "operate_type": "string",
      "to_path": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
