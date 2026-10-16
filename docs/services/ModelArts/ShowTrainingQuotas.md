# ShowTrainingQuotas

获取训练配额接口用于查询用户在ModelArts服务中的训练资源配额信息。
该接口适用于以下场景：当用户需要了解当前可用的训练资源配额，以便合理规划和管理训练任务时，可以通过此接口获取配额详情。使用该接口的前提条件是用户已登录并具有查看配额的权限。响应消息体中包含用户已创建的训练作业个数、剩余可创建个数等。若用户无权限或配额信息为空，接口将返回相应的错误信息或空列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource
    optional    string    query    **参数解释**：配额的资源类型。
    **约束限制**：当前支持的传参：job-num（作业个数的配额）。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --user_id
    optional    string    query    **参数解释**：用户ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowTrainingQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].resource
    string    **参数解释**：配额的资源类型，当前支持：job-num，作业的个数配额。
    **取值范围**：不涉及。
  quotas.[N].quota
    integer    **参数解释**：配额个数。
    **取值范围**：不涉及。
  quotas.[N].used
    integer    **参数解释**：已使用的个数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "quota": 10000,
      "resource": "job-num",
      "used": 25
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
