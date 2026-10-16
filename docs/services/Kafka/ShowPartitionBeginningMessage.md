# ShowPartitionBeginningMessage

查询分区最早消息的位置。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/management/topics/{{topic}}/partitions/{{partition}}/beginning-message`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --partition
    required    integer    path    **参数解释**：
    分区编号。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topic
    required    string    path    **参数解释**：
    Topic名称。
    **约束限制**：
    Topic名称必须以字母开头且只支持大小写字母、中横线、下划线以及数字。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ShowPartitionBeginningMessage --cli-profile=profileName --project_id=value --instance_id=value --partition=1 --topic=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及。
  partition
    integer    **参数解释**：
    分区编号。
    **取值范围**：
    不涉及。
  offset
    integer    **参数解释**：
    消息位置。
    **取值范围**：
    不涉及。
  timestamp
    integer    **参数解释**：
    生产消息的时间。
    格式为Unix时间戳。单位为毫秒。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "offset": 9,
  "partition": 0,
  "timestamp": 1568125039164,
  "topic": "mytest"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
