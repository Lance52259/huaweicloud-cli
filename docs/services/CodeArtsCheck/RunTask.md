# RunTask

执行检查任务。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/tasks/{{task_id}}/run`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务ID
  --access_token
    optional    string    body    该任务对应临时仓库有权限的用户token
  --git_branch
    optional    string    body    该任务对应的临时仓库分支
  --git_url
    optional    string    body    该任务对应的临时仓库地址
  --username
    optional    string    body    该任务对应临时仓库有权限的用户名
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck RunTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck RunTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_token": "value",
    "git_branch": "value",
    "git_url": "value",
    "username": "value"
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud CodeArtsCheck RunTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  exec_id
    string    执行id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "exec_id": "d163535d0*******81d6a7654443e"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
