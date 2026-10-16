# ShowDrugJobStatistics

统计药物作业数量和调用次数。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/drug-jobs/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --status
    optional    string    query    **参数解释**：
    作业运行状态。
    **约束限制**：
    不涉及
    **取值范围**：
    * WAITING：等待中
    * RUNNING：运行中
    * FINISHED：完成
    * FAILED：失败
    * CANCELLED：取消
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud eiHealth ShowDrugJobStatistics/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quantity_statistics.[N].user_name
    string    **参数解释**：
    用户名。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  quantity_statistics.[N].user_id
    string    **参数解释**：
    用户id。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  quantity_statistics.[N].job_type
    string    **参数解释**：
    作业类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  quantity_statistics.[N].status
    string    **参数解释**：
    作业状态。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  quantity_statistics.[N].count
    integer    **参数解释**：
    作业数量。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  usage_statistics.[N].user_name
    string    **参数解释**：
    用户名。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  usage_statistics.[N].user_id
    string    **参数解释**：
    用户id。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  usage_statistics.[N].job_type
    string    **参数解释**：
    作业类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  usage_statistics.[N].charge_sum
    number    **参数解释**：
    作业使用量。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quantity_statistics": [
    {
      "count": 3,
      "job_type": "FEP",
      "status": "FINISHED",
      "user_id": "0d5358d6a200d0f67em",
      "user_name": "userA"
    },
    {
      "count": 5,
      "job_type": "ADMET",
      "status": "FAILED",
      "user_id": "0d5358d6a200d0f67ef",
      "user_name": "userB"
    }
  ],
  "usage_statistics": [
    {
      "charge_sum": 3.5,
      "job_type": "FEP",
      "user_id": "0d5358d6a200d0f67em",
      "user_name": "userA"
    },
    {
      "charge_sum": 2.5,
      "job_type": "ADMET",
      "user_id": "0d5358d6a200d0f67ef",
      "user_name": "userB"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
