# UpdatePassword

修改缓存实例的密码。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/password`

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
    required    string    body    新密码
  --old_password
    required    string    body    旧密码
```

## 请求示例

```bash
hcloud DCS UpdatePassword --cli-profile=profileName --project_id=value --instance_id=value --new_password=value --old_password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lock_time
    string    锁定时间。验证失败时和锁定时该参数返回不为null
  result
    string    密码修改结果：
    - 成功：success；
    - 密码验证失败：passwordFailed；
    - 已锁定：locked；
    - 失败：failed。
  lock_time_left
    string    锁定剩余时间。锁定时该参数返回不为null
  retry_times_left
    string    密码验证剩余次数。验证失败时该参数返回不为null
  message
    string    修改结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lock_time": "0",
  "lock_time_left": "0",
  "message": "Modify DCSInstance password success.",
  "result": "success",
  "retry_times_left": "5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
