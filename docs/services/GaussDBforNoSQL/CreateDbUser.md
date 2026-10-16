# CreateDbUser

在Redis实例中创建数据库帐号。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/redis/instances/{{instance_id}}/db-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --users.[N].databases.[N]
    optional    array<string>    body    账号授权的数据库名称列表，至少指定一个数据库。
  --users.[N].name
    optional    string    body    账号名称。
    
    小于36个字符，以字母开头，仅包含数字、字母、中划线、下划线。
  --users.[N].password
    optional    string    body    - 密码长度为8~32位。
    
    - 密码需包含大写字母、小写字母、数字和特殊字符中的至少三种，支持的特殊字符为!@#$%^&*()_+-= 。
  --users.[N].privilege
    optional    string    body    账号权限。
    
    - 取值"ReadOnly"：账号为只读权限；
    - 取值"ReadWrite"：账号为读写权限。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL CreateDbUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL CreateDbUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "users": [
      {
        "databases": [
          {}
        ],
        "name": "value",
        "password": "value",
        "privilege": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL CreateDbUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
