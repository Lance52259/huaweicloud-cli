# CreateJobAuthInfo

该API用于创建跨源认证。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/datasource/auth-infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_info_name
    required    string    body    证书名
  --datasource_type
    required    string    body    数据源类型，目前支持CSS,KRB,passwd,Kafka_SSL
  --certificate_location
    optional    string    body    用户安全集群的证书路径，目前只支持OBS路径，cer类型文件
  --key_password
    optional    string    body    key密码
  --keystore_location
    optional    string    body    keystore配置文件obs路径
  --keystore_password
    optional    string    body    keystore配置文件密码
  --keytab
    optional    string    body    keytab配置文件obs路径
  --krb5_conf
    optional    string    body    krb5配置文件obs路径
  --password
    optional    string    body    用户安全集群的新登录密码
  --truststore_location
    optional    string    body    truststore配置文件obs路径
  --truststore_password
    optional    string    body    truststore配置文件密码
  --user_name
    optional    string    body    用户安全集群的新登录用户名
```

## 请求示例

1. 执行 `hcloud DLI CreateJobAuthInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateJobAuthInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth_info_name": "value",
    "certificate_location": "value",
    "datasource_type": "value",
    "key_password": "value",
    "keystore_location": "value",
    "keystore_password": "value",
    "keytab": "value",
    "krb5_conf": "value",
    "password": "value",
    "truststore_location": "value",
    "truststore_password": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateJobAuthInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Connection 503fc86a-5e60-4349-92c2-7e399404fa8a is not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
