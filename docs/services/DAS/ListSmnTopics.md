# ListSmnTopics

获取SMN主题列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/health-report/get-smn-topic-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页的数据量
  --offset
    optional    integer    query    偏移数值
```

## 请求示例

```bash
hcloud DAS ListSmnTopics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
  request_id
    string    请求的唯一标识ID
  topic_count
    integer    返回的Topic个数
  topics.[N].topic_urn
    string    Topic的唯一的资源标识
  topics.[N].name
    string    创建topic的名字
  topics.[N].display_name
    string    Topic的显示名，推送邮件消息时，作为邮件发件人显示
  topics.[N].push_policy
    string    消息推送的策略，0表示发送失败保留到失败队列，1表示直接丢弃发送失败的消息
  topics.[N].enterprise_project_id
    string    企业项目ID
  topics.[N].topic_id
    string    主题ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
