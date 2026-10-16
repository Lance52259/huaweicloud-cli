# SetHistoryTransactionSwitchNew

设置历史事务开关

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/transaction/{{instance_id}}/set-history-transaction-switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    body    数据库类型
  --switch_on
    required    boolean    body    开关状态
```

## 请求示例

```bash
hcloud DAS SetHistoryTransactionSwitchNew --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value --switch_on=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
  status
    integer    状态值
  error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_msg": "string",
  "status": 0,
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
