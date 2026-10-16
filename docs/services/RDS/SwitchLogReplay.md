# SwitchLogReplay

中止/恢复wal日志回放

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/log-replay/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    语言
  --instance_id
    required    string    path    实例id
  --pause_log_replay
    required    string    body    “true”表示中止回放，“false”表示恢复回放，其他情况表示不做操作
```

## 请求示例

```bash
hcloud RDS SwitchLogReplay --cli-profile=profileName --project_id=value --X-Language=value --instance_id=value --pause_log_replay=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "operate successfully"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200005",
  "error_msg": "Parameter error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
