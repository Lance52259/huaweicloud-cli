# ShowRecoveryTimeWindow

查询wal日志恢复时间窗

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/recovery-time`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    操作的实例ID
```

## 请求示例

```bash
hcloud RDS ShowRecoveryTimeWindow --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "recovery_max_time": "2024-08-20 22:53:28+10",
  "recovery_min_time": "2024-08-17 19:17:35+10"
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
