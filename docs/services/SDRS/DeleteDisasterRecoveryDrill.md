# DeleteDisasterRecoveryDrill

删除指定的容灾演练。删除后：
容灾演练服务器、容灾演练服务器上挂载的磁盘和网卡将被一并删除。
演练VPC、演练VPC的子网不会被删除。您可以继续使用该VPC创建其他云服务器。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/disaster-recovery-drills/{{disaster_recovery_drill_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disaster_recovery_drill_id
    required    string    path    容灾演练的ID。
```

## 请求示例

```bash
hcloud SDRS DeleteDisasterRecoveryDrill --cli-profile=profileName --project_id=value --disaster_recovery_drill_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000011db92d34587db9d20df32ch"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
