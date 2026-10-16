# ShowSecurityPermissionManagementDiagnoseResult

查询数据权限控制模块诊断结果。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/diagnose/permission-management`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowSecurityPermissionManagementDiagnoseResult --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    诊断任务id。
  check_time
    integer    最新检测时间。
  scanning
    boolean    是否正在诊断。
  high_permission.result
    string    检测结果
    * NO_RISK 无风险
    * MEDIUM_RISK 中风险
    * HIGH_RISK 高风险
    * NOT_SCANNED 未扫描
  high_permission.workspace_admin
    string    空间管理员用户列表。
  high_permission.security_administrator
    string    安全管理员用户列表。
  unreasonable_permission.result
    string    检测结果
    * NO_RISK 无风险
    * MEDIUM_RISK 中风险
    * HIGH_RISK 高风险
    * NOT_SCANNED 未扫描
  unreasonable_permission.count
    integer    存在风险的权限控制数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_time": 1703488426000,
  "high_permission": {
    "result": "MEDIUM_RISK",
    "security_administrator": "user1,user2,user3",
    "workspace_admin": "user1,user2,user3"
  },
  "scanning": false,
  "task_id": "6f28400297cc4402adfb13ce7533f996",
  "unreasonable_permission": {
    "count": 7,
    "result": "MEDIUM_RISK"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
