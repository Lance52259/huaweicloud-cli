# ResetAclAccountPassWord

重置ACL账号密码。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/accounts/{{account_id}}/password/reset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --account_id
    required    string    path    ACL账号ID。
  --instance_id
    required    string    path    实例ID。
  --new_password
    optional    string    body    新密码
    - 输入长度为8到64位的字符串。
    - 不能包含正序逆序用户名。
    - 必须包含如下四种字符中的三种组合（不允许包含冒号）：
      - 小写字母
      - 大写字母
      - 数字
      - 特殊字符包括（`~!@#$%^&*()-_=+\|{},<.>/?）
  --old_password
    optional    string    body    旧密码
```

## 请求示例

1. 执行 `hcloud DCS ResetAclAccountPassWord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ResetAclAccountPassWord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "new_password": "value",
    "old_password": "value"
  },
  "path": {
    "account_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS ResetAclAccountPassWord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    任务执行成功代码。
  message
    string    重置结果说明信息。
  lock_time
    string    锁定时间。验证失败时和锁定时该参数返回不为null
  lock_time_left
    string    锁定剩余时间。锁定时该参数返回不为null
  retry_times_left
    string    密码验证剩余次数。验证失败时该参数返回不为null
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "1",
  "lock_time": "0",
  "lock_time_left": "0",
  "message": "Reset DCSInstance password success.",
  "retry_times_left": "5"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4961"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
