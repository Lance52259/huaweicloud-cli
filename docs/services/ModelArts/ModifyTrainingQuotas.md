# ModifyTrainingQuotas

修改训练配额接口用于修改用户在ModelArts服务中的训练资源配额信息。
该接口适用于以下场景：当管理员需要调整用户的训练资源配额（如作业个数配额、自动老化开关、配额告警通知等）时，可以通过此接口进行修改。使用该接口的前提条件是用户已登录并具有修改配额的权限。修改成功后，用户的训练资源配额将被更新。若用户无权限或配额信息无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/training-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --quotas.[N].quota
    required    integer    body    **参数解释**：配额个数。
    **约束限制**：取值约束因资源类型而异：job-retention-enabled取值0（关闭）或1（开启）；job-num-quota-notify固定为0，通知主题URN存于extra_info；其余资源类型要求不小于1。
    **取值范围**：0 ~ 2147483647。
    **默认取值**：不涉及。
  --quotas.[N].resource
    required    string    body    **参数解释**：配额的资源类型。
    **约束限制**：不涉及。
    **取值范围**：枚举值如下：
    - job-num: 作业个数配额
    - visual-job-num: 可视化作业个数配额
    - job-retention-enabled: 用户级作业自动老化开关
    - job-num-quota-notify: 配额告警SMN通知配置
    **默认取值**：不涉及。
  --user_id
    required    string    body    **参数解释**：用户ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --quotas.[N].extra_info
    optional    string    body    **参数解释**：配额的额外信息。
    **约束限制**：当resource为job-num-quota-notify时，该字段存储SMN通知主题URN。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --quotas.[N].used
    optional    integer    body    **参数解释**：已使用的个数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ModifyTrainingQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ModifyTrainingQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "quotas": [
      {
        "extra_info": "value",
        "quota": 1,
        "resource": "value",
        "used": 1
      }
    ],
    "user_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts ModifyTrainingQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_id
    string    **参数解释**：用户ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  quotas.[N].resource
    string    **参数解释**：配额的资源类型。
    **约束限制**：不涉及。
    **取值范围**：枚举值如下：
    - job-num: 作业个数配额
    - visual-job-num: 可视化作业个数配额
    - job-retention-enabled: 用户级作业自动老化开关
    - job-num-quota-notify: 配额告警SMN通知配置
    **默认取值**：不涉及。
  quotas.[N].quota
    integer    **参数解释**：配额个数。
    **约束限制**：取值约束因资源类型而异：job-retention-enabled取值0（关闭）或1（开启）；job-num-quota-notify固定为0，通知主题URN存于extra_info；其余资源类型要求不小于1。
    **取值范围**：0 ~ 2147483647。
    **默认取值**：不涉及。
  quotas.[N].used
    integer    **参数解释**：已使用的个数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  quotas.[N].extra_info
    string    **参数解释**：配额的额外信息。
    **约束限制**：当resource为job-num-quota-notify时，该字段存储SMN通知主题URN。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "quota": 20000,
      "resource": "job-num"
    }
  ],
  "user_id": "fa412c98-6d94-42a2-891a-99cd1da93916"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
