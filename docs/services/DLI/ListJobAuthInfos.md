# ListJobAuthInfos

该API用于查询跨源认证信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/datasource/auth-infos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_info_name
    optional    string    query    认证信息名称
  --limit
    optional    integer    query    默认为100
  --offset
    optional    integer    query    默认为0
```

## 请求示例

```bash
hcloud DLI ListJobAuthInfos --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auth_infos.[N].auth_info_name
    string    用户安全集群的登录用户名
  auth_infos.[N].certificate_location
    string    用户安全集群的证书路径，目前只支持OBS路径，cer类型文件
  auth_infos.[N].create_time
    integer    创建时间戳
  auth_infos.[N].datasource_type
    string    数据源类型，目前支持CSS,KRB,passwd,Kafka_SSL
  auth_infos.[N].keystore_location
    string    keystore配置文件obs路径
  auth_infos.[N].keytab
    string    keytab配置文件obs路径
  auth_infos.[N].krb5_conf
    string    krb5配置文件obs路径
  auth_infos.[N].owner
    string    所属用户名
  auth_infos.[N].truststore_location
    string    truststore配置文件obs路径
  auth_infos.[N].update_time
    integer    更新时间戳
  auth_infos.[N].user_name
    string    用户安全集群的登录密码
  count
    integer    认证信息个数
  is_success
    boolean    是否成功
  message
    string    请求消息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connection_id": "503fc86a-5e60-4349-92c2-7e399404fa8a",
  "is_success": true,
  "message": "",
  "privileges": [
    {
      "applicant_project_id": "330e068af1334c9782f4226acc00a2e2",
      "object": "edsconnections.503fc86a-5e60-4349-92c2-7e399404fa8a",
      "privileges": [
        "BIND_QUEUE"
      ]
    }
  ]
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
