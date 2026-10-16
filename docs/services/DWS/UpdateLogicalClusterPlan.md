# UpdateLogicalClusterPlan

编辑逻辑集群增删计划。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/clusters/{{cluster_id}}/logical-cluster-plans/{{plan_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --plan_id
    required    string    path    **参数解释**：
    逻辑集群增删计划ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --actions.[N].id
    optional    string    body    **参数解释**：
    逻辑集群增删行动ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --actions.[N].strategy
    optional    string    body    **参数解释**：
    更新逻辑集群增删计划行为Cron策略表达式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --actions.[N].type
    optional    string    body    **参数解释**：
    更新逻辑集群增删计划行动类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    create：创建
    delete：删除
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS UpdateLogicalClusterPlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateLogicalClusterPlan --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actions": [
      {
        "id": "value",
        "strategy": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "plan_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateLogicalClusterPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    **参数解释**：
    错误码。
    **取值范围**：
    不涉及。
  error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "DWS.0000",
  "error_msg": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
