# ShowSmnTopicInfo

SMN主题查询。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/smn/topic-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
```

## 请求示例

```bash
hcloud DRS ShowSmnTopicInfo/v5 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topics.[N].name
    string    Topic的名字。
  topics.[N].urn
    string    Topic的唯一的资源标识。
  topics.[N].description
    string    Topic的描述信息。
  topics.[N].push_policy
    string    消息推送的策略，取值：
    - RETRY_ON_FAILURE：发送失败，保留到失败队列。
    - DROP_ON_FAILURE：直接丢弃发送失败的消息。
  total_count
    integer    主题总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topics": [
    {
      "push_policy": "RETRY_ON_FAILURE",
      "topic_description": "",
      "topic_name": "lihua",
      "topic_urn": "urn:smn:cn-southwest-184:5237e10fe9aa4ad5b16b6a5245248314:lihua"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DRS.M00261",
  "error_msg": "Invalid project ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
