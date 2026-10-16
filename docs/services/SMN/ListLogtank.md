# ListLogtank

查询指定Topic绑定的云日志。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/logtanks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN ListLogtank --cli-profile=profileName --project_id=value --topic_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识
  count
    integer    云日志信息数量
  logtanks.[N].id
    string    云日志信息唯一的资源标识。
  logtanks.[N].log_group_id
    string    云日志服务日志组ID。
  logtanks.[N].log_stream_id
    string    云日志服务日志流ID。
  logtanks.[N].create_time
    string    创建时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  logtanks.[N].update_time
    string    更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "logtanks": [
    {
      "create_time": "2022-10-10T09:00:00Z",
      "id": "4ea80c8a68b840e19b4efd3a8f0d62ed",
      "log_group_id": "d1b6c352-ee45-4196-9230-c74b7894e356",
      "log_stream_id": "114960b4-1c26-48dd-93c2-4caae24aec49",
      "update_time": "2022-10-10T09:00:00Z"
    }
  ],
  "request_id": "f5c05cb70d264ca58d1080202ceba284"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
