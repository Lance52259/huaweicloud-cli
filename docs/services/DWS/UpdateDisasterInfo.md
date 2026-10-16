# UpdateDisasterInfo

该接口用于更新容灾配置操作。
容灾状态为“未启动”或“已停止”时，可以执行容灾配置修改操作。
新的配置在容灾重新启动后生效。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/disaster-recovery/{{disaster_recovery_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disaster_recovery_id
    required    string    path    **参数解释**：
    容灾ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --disaster_recovery.dr_status
    optional    string    body    **参数解释**：
    容灾状态。
    **取值范围**：
    - creating，容灾创建中。
    - create_failed，容灾创建失败。
    - unstart，容灾未启动。
    - starting，容灾启动中。
    - start_failed，容灾启动失败。
    - running，容灾运行中。
    - stopping，容灾停止中。
    - stop_failed，容灾停止失败。
    - switchovering，灾备切换中。
    - abnormal，容灾异常。
    - deleting，容灾删除中。
    - deleted，容灾已删除。
  --disaster_recovery.dr_sync_period
    optional    string    body    **参数解释**：
    容灾同步周期。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_to_role
    optional    string    body    **参数解释**：
    主集群角色。
    **取值范围**：
    不涉及。
  --disaster_recovery.reset_action
    optional    string    body    **参数解释**：
    设置容灾动作。
    **取值范围**：
    不涉及。
  --disaster_recovery.send_request
    optional    integer    body    **参数解释**：
    是否发送请求。
    **取值范围**：
    不涉及。
  --disaster_recovery.standby_to_role
    optional    string    body    **参数解释**：
    备集群角色。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS UpdateDisasterInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateDisasterInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "disaster_recovery": {
      "dr_status": "value",
      "dr_sync_period": "value",
      "primary_to_role": "value",
      "reset_action": "value",
      "send_request": 1,
      "standby_to_role": "value"
    }
  },
  "path": {
    "disaster_recovery_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateDisasterInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery.id
    string    **参数解释**：
    容灾ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disaster_recovery": {
    "id": "xxxx"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
