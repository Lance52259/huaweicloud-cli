# ResetPassword

重置缓存实例的密码。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/password/reset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --new_password
    optional    string    body    重置的新密码
  --no_password_access
    optional    boolean    body    是否重置为免密码访问缓存实例
```

## 请求示例

```bash
hcloud DCS ResetPassword --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  retry_times_left
    string    密码验证剩余次数
  lock_time
    string    锁定时间
  lock_time_left
    string    锁定剩余时间
  code
    string    **参数解释**：
    重置密码结果编号。
    **取值范围**：
    - 1：重置密码成功。
    - 3：实例被锁定。
  message
    string    **参数解释**：
    重置密码结果信息。
    **取值范围**：
    - success
    - instance is locked
  ext_message
    string    **参数解释**：
    重置密码错误信息，若重置密码成功，则为null。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lock_time": "0",
  "lock_time_left": "0",
  "retry_times_left": "5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
