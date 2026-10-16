# CreateKeyStore

- "创建租户专属密钥库，专属密钥库使用DHSM实例作为密钥的存储"

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/keystores`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
```

## 请求示例

1. 执行 `hcloud KMS CreateKeyStore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateKeyStore --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": "value",
    "hsm_ca_cert": "value",
    "hsm_cluster_id": "value",
    "keystore_alias": "value",
    "keystore_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS CreateKeyStore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
