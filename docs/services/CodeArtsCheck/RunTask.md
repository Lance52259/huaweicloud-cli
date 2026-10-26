# RunTask

执行检查任务。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/tasks/{{task_id}}/run`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck RunTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck RunTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck RunTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
