# CreateExternalEntity

用户通过在指定边缘节点上设置外部实体的接入信息

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/externals`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --connection_type
    required    string    body    连接类型
  --external_id
    required    string    body    外部实体Id，节点下唯一
  --protocol
    required    string    body    连接外部实体的协议类型
  --mqtt_connection_info.auth_type
    optional    string    body    鉴权类型。支持密钥认证接入(SECRET)和证书认证接入(CERTIFICATES)两种方式。使用密钥认证接入方式(SECRET)填写user_name和user_name字段，使用证书认证接入方式(CERTIFICATES)填写privateKey和certificate字段
  --mqtt_connection_info.certificate
    optional    string    body    证书
  --mqtt_connection_info.client_id
    optional    string    body    mqtt连接时，client_id
  --mqtt_connection_info.password
    optional    string    body    密码
  --mqtt_connection_info.private_key
    optional    string    body    证书密钥
  --mqtt_connection_info.qos
    optional    integer    body    服务质量,默认为0,表示最多一次的传输,1表示至少一次,2表示仅一次.
  --mqtt_connection_info.server_address
    optional    string    body    采用cleint方式连接时，mqtt服务器地址
  --mqtt_connection_info.user_name
    optional    string    body    用户名
  --space_id
    optional    string    body    资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的外部实体归属到IoDA哪个资源空间下的边缘节点设备下，否则创建的外部实体将会归属到默认资源空间下对应的边缘节点下,对应于IoDA的app_id.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge CreateExternalEntity/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateExternalEntity/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "connection_type": "CLIENT",
    "external_id": "test",
    "mqtt_connection_info": {
      "auth_type": "SECRET",
      "certificate": "MIIGsDCCBJigAwIBAgIIdrfb4YBBxtQwDQYJKoZIhvcNAQELBQAwgZIxCzAJBgNV",
      "client_id": "client_id",
      "password": "password",
      "private_key": "MIIGsDCCBJigAwIBAgIIdrfb4YBBxtQwDQYJKoZIhvcNAQELBQAwgZIxCzAJBgNV",
      "qos": "0",
      "server_address": "ssl://127.0.0.1:88883",
      "user_name": "user_name"
    },
    "protocol": "MQTT",
    "space_id": "jeQDJQZltU8iKgFFoW060F5SGZka"
  },
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge CreateExternalEntity/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  node_id
    string    节点ID
  space_id
    string    资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的外部实体归属到IoDA哪个资源空间下的边缘节点设备下，否则创建的外部实体将会归属到默认资源空间下对应的边缘节点下,对应于IoDA的app_id.
  external_id
    string    外部实体ID
  protocol
    string    接入协议类型：MQTT，HTTP。
  connection_type
    string    连接类型(client和server)
  create_time
    string    创建时间
  last_modify_time
    string    最后修改时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "connection_type": "string",
  "create_time": "string",
  "external_id": "string",
  "last_modify_time": "string",
  "node_id": "string",
  "protocol": "string",
  "space_id": "jeQDJQZltU8iKgFFoW060F5SGZka"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
