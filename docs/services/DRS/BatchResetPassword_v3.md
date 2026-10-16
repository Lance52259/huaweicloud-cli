# BatchResetPassword

任务启动之后需要修改源库/目标库密码时调用此接口。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/jobs/batch-modify-pwd`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N].db_password
    required    string    body    数据库密码
  --jobs.[N].end_point_type
    required    string    body    类型，so：源库；ta：目标库。
  --jobs.[N].job_id
    required    string    body    任务id
  --jobs.[N].kerberos.domain_name
    optional    string    body    域名
  --jobs.[N].kerberos.key_tab_file
    optional    string    body    key文件
  --jobs.[N].kerberos.krb5_conf_file
    optional    string    body    krb5配置文件
  --jobs.[N].kerberos.user_principal
    optional    string    body    Kerberos用户对象
```

## 请求示例

1. 执行 `hcloud DRS BatchResetPassword/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchResetPassword/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {
        "db_password": "value",
        "end_point_type": "value",
        "job_id": "value",
        "kerberos": {
          "domain_name": "value",
          "key_tab_file": "value",
          "krb5_conf_file": "value",
          "user_principal": "value"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchResetPassword/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    任务ID
  results.[N].status
    string    状态
  results.[N].end_point_type
    string    源库：so，目标库：ta
  results.[N].error_code
    string    错误码
  results.[N].error_msg
    string    错误信息
  count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "results": [
    {
      "end_point_type": "so",
      "id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "status": "success"
    },
    {
      "end_point_type": "ta",
      "id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
