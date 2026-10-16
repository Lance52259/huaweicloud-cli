# CreateDisasterRecoveryDrill

创建容灾演练。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/disaster-recovery-drills`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disaster_recovery_drill.name
    required    string    body    指定容灾演练的名称，最大支持长度为64个字节。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
  --disaster_recovery_drill.server_group_id
    required    string    body    保护组的ID。
  --disaster_recovery_drill.drill_vpc_id
    optional    string    body    演练虚拟私有云ID，不指定时系统会自动创建演练VPC。
```

## 请求示例

```bash
hcloud SDRS CreateDisasterRecoveryDrill --cli-profile=profileName --project_id=value --disaster_recovery_drill.name=value --disaster_recovery_drill.server_group_id=value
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
  "job_id": "0000000011db92d36662db9d20df32ch"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
