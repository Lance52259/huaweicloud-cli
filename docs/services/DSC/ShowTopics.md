# ShowTopics

查询告警通知主题，返回默认主题、已确认主题数量及列表

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdg/smn/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    页码
```

## 请求示例

```bash
hcloud DSC ShowTopics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    DSC告警主题ID（非消息通知服务主题ID）
  default_topic_urn
    string    默认消息通知主题的唯一资源标识符
  topic_count
    integer    已确认的消息通知主题数量
  topics.[N].name
    string    消息通知主题名称
  topics.[N].topic_urn
    string    消息通知主题的唯一资源标识符
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "default_topic_urn": "xxxxxx",
  "topic_count": 1,
  "topics": [
    {
      "name": "xxxxxx",
      "topic_urn": "xxxxxx"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
