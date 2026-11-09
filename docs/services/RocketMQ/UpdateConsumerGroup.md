# UpdateConsumerGroup

修改指定消费组参数。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group
    required    string    path    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --broadcast
    required    boolean    body    **参数解释**：
    是否设置为广播消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：使用广播消费。
    - false：不使用广播消费。
    **默认取值**：
    不涉及。
  --enabled
    required    boolean    body    **参数解释**：
    是否可以消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：可以消费。
    - false：不可以消费。
    **默认取值**：
    不涉及。
  --retry_max_time
    required    integer    body    **参数解释**：
    最大重试次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~16。
    **默认取值**：
    不涉及。
  --brokers.[N]
    optional    array<string>    body    **参数解释**：
    关联的代理列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --consume_orderly
    optional    boolean    body    **参数解释**：
    是否按顺序消费。
    **约束限制**：
    仅RocketMQ实例5.x版本需要填写此参数。[华为云Stack不支持此参数。](tag:hcs,hcs_oemout)
    **取值范围**：
    - true：顺序消费。
    - false：不按顺序消费。
    **默认取值**：
    不涉及。
  --group_desc
    optional    string    body    **参数解释**：
    消费组描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~200。
    **默认取值**：
    不涉及。
  --name
    optional    string    body    **参数解释**：
    待修改参数的消费组（消费组名称不支持修改）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RocketMQ UpdateConsumerGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ UpdateConsumerGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "broadcast": true,
    "brokers": [
      {}
    ],
    "consume_orderly": true,
    "enabled": true,
    "group_desc": "string",
    "name": "string",
    "retry_max_time": 0
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RocketMQ UpdateConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
