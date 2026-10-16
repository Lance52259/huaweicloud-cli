# AddDatabasePermission

授予云数据库 TaurusDB实例数据库用户数据库权限。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/db-users/privilege`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --users.[N].databases.[N].name
    required    string    body    数据库名称。
  --users.[N].databases.[N].readonly
    required    boolean    body    是否为只读权限：
    - true，表示只读。
    - false，表示可读写。
  --users.[N].host
    required    string    body    主机地址。
  --users.[N].name
    required    string    body    数据库用户名。
```

## 请求示例

1. 执行 `hcloud GaussDB AddDatabasePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB AddDatabasePermission --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "users": [
      {
        "databases": [
          {
            "name": "value",
            "readonly": true
          }
        ],
        "host": "value",
        "name": "value"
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
hcloud GaussDB AddDatabasePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    授予用户权限的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
