# ListTopicMessageStatistics

查询Topic的发送数据详情，最多支持查询31天内所有计量数据

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --end_time
    required    string    query    结束时间，取UTC时区的整点时间(支持查询近31天的计量数据)。
  --start_time
    required    string    query    起始时间，取UTC时区的整点时间(支持查询近31天的计量数据)。
```

## 请求示例

```bash
hcloud SMN ListTopicMessageStatistics --cli-profile=profileName --project_id=value --topic_urn=value --end_time=value --start_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  total.sms
    integer    短信发送总量
  statistics.[N].count.sms
    integer    短信发送数量
  statistics.[N].start_time
    string    起始时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "stringxxxxxxxxxxxxxxx",
  "statistics": [
    {
      "count": {
        "sms": 123
      },
      "start_time": "2025-02-17T16:00:00Z"
    }
  ],
  "total": {
    "sms": 123
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
