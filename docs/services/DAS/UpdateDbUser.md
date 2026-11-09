# UpdateDbUser

修改注册在DAS里的数据库用户名和密码。此接口不会修改数据库实例上的数据库用户对象的用户名和密码。请确保输入的用户名和密码是已经存在并且是正确的。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/db-users/{{db_user_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --db_user_id
    required    string    path    数据库用户ID。用户使用数据库账号与数据库建立的连接ID（数据库用户ID由注册数据库用户接口创建）。
  --instance_id
    required    string    path    实例ID
  --db_user_password
    required    string    body    数据库用户密码
  --db_username
    required    string    body    数据库用户名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS UpdateDbUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS UpdateDbUser --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "db_user_password": "string",
    "db_username": "string"
  },
  "path": {
    "db_user_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS UpdateDbUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    修改结果，修改成功返回OK
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
