# ShowQuotas

查询租户最大可以创建的实例个数和已创建的实例个数，以及每个实例最大可以创建标签的个数。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --includeTagsQuota
    optional    string    query    **参数解释**：
    是否包含标签配额标志。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：包含配额。
    - false：不包含配额。
    **默认取值**：
    true。
  --onlyQuota
    optional    string    query    **参数解释**：
    查询指定配额引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    - reliability：RocketMQ消息引擎别称。
    - kafka：kafka消息引擎别称。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RocketMQ ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    **参数解释**：
    支持[rabbitmqInstance、](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,fcs,ax,srg)kafkaInstance、rocketmqInstance、tags。
    [- rabbitmqInstance表示RabbitMQ实例配额。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,fcs,ax,srg)
    - kafkaInstance表示Kafka实例配额。
    - rocketmqInstance表示RocketMQ实例配额。
    - tags表示标签的配额。
    - kafkaInstancePublic表示kafka公网配额，已弃用。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  quotas.resources.[N].quota
    integer    **参数解释**：
    租户最大可以创建的实例个数，或者每个实例最大可以创建的标签个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  quotas.resources.[N].used
    integer    **参数解释**：
    已创建的实例个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 0,
        "type": "string",
        "used": 0
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
