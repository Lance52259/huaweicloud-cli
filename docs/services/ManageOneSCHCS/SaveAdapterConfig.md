# SaveAdapterConfig

保存流程对接的配置

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/approval/v3.0/adapter-configs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --connect_uri
    required    string    body    连通性接口URL
  --ip
    required    string    body    适配服务的ip。
  --name
    required    string    body    流程对接名称
  --port
    required    string    body    适配服务的端口号。
  --protocol
    required    string    body    端口协议（http/https）
  --start_uri
    required    string    body    启动流程接口URL
  --system_type
    required    string    body    系统类型(custom定制系统/manageone云联邦)
  --workflow_uri
    required    string    body    查询流程定义接口URL
  --certificate
    optional    string    body    认证方式（single单向认证/double双向认证/nocert无认证方式，protocol选择http时为nocert，system_type为manageone时为single）
  --certificate_type
    optional    string    body    证书类型（内部属性，请求参数不使用该参数）
  --creator_id
    optional    string    body    创建者ID（内部属性，请求参数不使用该参数）
  --keystore
    optional    string    body    客户端证书文件名，certificate为double时必填。
  --keystore_id
    optional    string    body    客户端证书ID，有客户端证书时必填。
  --keystore_key
    optional    string    body    客户端证书密钥，有客户端证书时必填。
  --truststore
    optional    string    body    服务端证书文件名，system_type为custom，有认证时必填。
  --truststore_key
    optional    string    body    服务端证书密钥，有服务端证书时必填。
  --truststorey_id
    optional    string    body    服务端证书ID，有服务端证书时必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS SaveAdapterConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS SaveAdapterConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "certificate": "value",
    "certificate_type": "value",
    "connect_uri": "value",
    "creator_id": "value",
    "ip": "value",
    "keystore": "value",
    "keystore_id": "value",
    "keystore_key": "value",
    "name": "value",
    "port": "value",
    "protocol": "value",
    "start_uri": "value",
    "system_type": "value",
    "truststore": "value",
    "truststore_key": "value",
    "truststorey_id": "value",
    "workflow_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS SaveAdapterConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
