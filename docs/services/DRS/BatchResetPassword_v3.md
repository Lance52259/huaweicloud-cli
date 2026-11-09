# BatchResetPassword

任务启动之后需要修改源库/目标库密码时调用此接口。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/jobs/batch-modify-pwd`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DRS BatchResetPassword/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchResetPassword/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {
        "db_password": "string",
        "end_point_type": "so",
        "job_id": "string",
        "kerberos": {
          "domain_name": "string",
          "key_tab_file": "string",
          "krb5_conf_file": "string",
          "user_principal": "string"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS BatchResetPassword/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
