# CreateJobAuthInfo

该API用于创建跨源认证。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/datasource/auth-infos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateJobAuthInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateJobAuthInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_info_name": "string",
    "certificate_location": "string",
    "datasource_type": "string",
    "key_password": "string",
    "keystore_location": "string",
    "keystore_password": "string",
    "keytab": "string",
    "krb5_conf": "string",
    "password": "string",
    "truststore_location": "string",
    "truststore_password": "string",
    "user_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateJobAuthInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
