# SwitchoverDisasterRecovery

该接口用于容灾进行灾备切换操作。
“灾备切换”按钮用于在容灾正常情况下主备倒换操作。
容灾状态为“运行中”时可以执行灾备切换操作。
灾备切换需要一定时间，在此期间，原生产集群将不可用。
不同场景下进行灾备切换，RPO（Recovery Point Object，灾难发生后，系统和数据必须恢复到的时间点要求。）说明如下：
生产集群在“可用”的状态下，RPO=0。
生产集群在“不可用”的状态下，无法保证RPO=0，但数据至少可恢复到生产集群“最近容灾成功时间”。
仅支持DWS 2.0集群。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/disaster-recovery/{{disaster_recovery_id}}/switchover`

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
```

## 请求示例

```bash
hcloud DWS SwitchoverDisasterRecovery --cli-profile=profileName --project_id=value --disaster_recovery_id=value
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
    "id": "e59d6b86-9072-46eb-a996-13f8b44994c1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
