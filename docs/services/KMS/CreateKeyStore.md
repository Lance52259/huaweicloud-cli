# CreateKeyStore

- "创建租户专属密钥库，专属密钥库使用DHSM实例作为密钥的存储"

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/keystores`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keystore_alias
    required    string    body    专属密钥库别名，取值范围为1到255个字符，满足正则匹配“^[a-zA-Z0-9:/_-]{1,255}$”，且不与已有的专属密钥库别名重名。
  --cluster_id
    optional    string    body    集群ID。当类型为DHSM时，cluster_id为hsm_cluster_id。当类型为CDMS时，为cdms_cluster_id
  --hsm_ca_cert
    optional    string    body    DHSM集群的CA证书
  --hsm_cluster_id
    optional    string    body    DHSM集群Id，要求集群当前未创建专属密钥库。
  --keystore_type
    optional    string    body    专属密钥库集群类型。DHSM表示专属加密服务集群，CDMS表示密码卡集群,DEFAULT表示KMS原有集群
  --proxy_access_key_id
    optional    string    body    **参数解释：**
    仅XKS类型的密钥库支持；必选，访问XKS-Proxy的凭据ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --proxy_secret_access_key
    optional    string    body    **参数解释：**
    仅XKS类型的密钥库支持；必选，访问XKS-Proxy的凭据Key
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --proxy_uri_endpoint
    optional    string    body    **参数解释：**
    仅XKS类型的密钥库支持；可选，表示Xks-Proxy的域名信息
    **约束限制：**
    ^https:\/\/[^\s]+
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --proxy_uri_path
    optional    string    body    **参数解释：**
    仅XKS类型的密钥库支持；必选，Xks-Proxy的路径前缀
    **约束限制：**
    ^\/(?:[a-zA-Z0-9\/_-]{0,127})$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --proxy_vpc_endpoint_service_name
    optional    string    body    **参数解释：**
    仅XKS类型的密钥库支持；必选，Xks-Proxy的终端节点服务名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --proxy_vpc_endpoint_service_owner
    optional    string    body    **参数解释：**
    仅XKS类型的密钥库支持；必选，终端节点服务所属账号
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KMS CreateKeyStore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateKeyStore --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_id": "string",
    "hsm_ca_cert": "string",
    "hsm_cluster_id": "string",
    "keystore_alias": "string",
    "keystore_type": "DEFAULT",
    "proxy_access_key_id": "string",
    "proxy_secret_access_key": "string",
    "proxy_uri_endpoint": "string",
    "proxy_uri_path": "string",
    "proxy_vpc_endpoint_service_name": "string",
    "proxy_vpc_endpoint_service_owner": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KMS CreateKeyStore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keystore.keystore_id
    string    密钥库ID
  keystore.domain_id
    string    用户域ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keystore": {
    "domain_id": "b168fe00ff56492495a7d22974df2d0b",
    "keystore_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
