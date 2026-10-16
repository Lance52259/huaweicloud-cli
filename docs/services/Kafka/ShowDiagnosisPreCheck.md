# ShowDiagnosisPreCheck

消息积压诊断预检查

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/diagnosis-check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --group
    required    string    query    消费组名称
  --topic
    required    string    query    主题名称
```

## 请求示例

```bash
hcloud Kafka ShowDiagnosisPreCheck --cli-profile=profileName --project_id=value --instance_id=value --group=value --topic=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    预检查项名称
  [N].reason
    string    预检查失败原因
  [N].success
    boolean    预检查是否正常
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "name": "RAM",
    "reason": "1,2",
    "success": false
  },
  {
    "name": "CPU",
    "reason": "1,2",
    "success": false
  },
  {
    "name": "SUBSCRIPTION",
    "reason": "0,2",
    "success": false
  },
  {
    "name": "LAG",
    "reason": "{\"0\":10159908,\"1\":9768464,\"2\":9361706}",
    "success": false
  },
  {
    "name": "PRODUCE",
    "reason": "{\"1694571420000\":14.159}",
    "success": false
  }
]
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
