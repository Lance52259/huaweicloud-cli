# BatchDeleteInstances

批量删除实例。**实例删除后，实例中原有的数据将被删除，且没有备份，请谨慎操作。**

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    **参数解释**：
    对实例的操作：delete。
    **约束限制**：
    不涉及。
    **取值范围**：
     - delete
    **默认取值**：
    不涉及
  --all_failure
    optional    string    body    **参数解释**：
    参数值为reliability，表示删除租户所有创建失败的RocketMQ实例。
    **约束限制**：
    不涉及。
    **取值范围**：
    - reliability
    **默认取值**：
    不涉及。
  --force_delete
    optional    boolean    body    **参数解释**：
    是否强删除。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：强删除，强删除实例不进入回收站。
    - false：弱删除，开启回收站功能后，实例进入回收站。
    **默认取值**：
    不涉及。
  --instances.[N]
    optional    array<string>    body    **参数解释**：
    实例的ID列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ BatchDeleteInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ BatchDeleteInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "all_failure": "value",
    "force_delete": true,
    "instances": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ BatchDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].result
    string    **参数解释**：
    操作结果。
    **约束限制**：
    不涉及。
    **取值范围**：
    - success
    - failed
    **默认取值**：
    不涉及。
  results.[N].instance
    string    实例ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "instance": "019cacb7-4ff0-4d3c-9f33-f5f7b7fdc0e6",
      "result": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
