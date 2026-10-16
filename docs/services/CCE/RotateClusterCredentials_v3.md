# RotateClusterCredentials

该API用于轮转指定集群的证书

> 只支持1.15.11及以上集群版本
> 操作完成后，用户集群组件的证书有效期会续期5年。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/rotatecredentials`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --component
    required    string    body    **参数解释：**
     需要轮转的组件名称。
    **约束限制：**
    不涉及
    **取值范围：**
    - all：轮转CCE集群证书。
    - service-account-controller：轮转ServiceAccount token相关证书。
    - custom：轮转用户自有证书，指定此参数时，需同时指定certContent参数。
    
    **默认取值：**
    不涉及
  --certContent.ca
    optional    string    body    authenticating_proxy模式配置的x509格式CA证书(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
    
    
    最大长度：1M
  --certContent.cert
    optional    string    body    authenticating_proxy模式配置的x509格式CA证书签发的客户端证书，用于kube-apiserver到扩展apiserver的认证。(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
  --certContent.privateKey
    optional    string    body    authenticating_proxy模式配置的x509格式CA证书签发的客户端证书时对应的私钥，用于kube-apiserver到扩展apiserver的认证。Kubernetes集群使用的私钥尚不支持密码加密，请使用未加密的私钥。(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
  --certificateExpirationTime
    optional    integer    body    **参数解释：**
     轮转证书后，用于验证ServiceAccount Token签名的旧证书保留时间。
     为了保证基于旧证书签发的ServiceAccount Token在证书轮转后能验签通过，CCE会保留老证书一段时间，具体规则如下：
    - 首次轮转时，CCE会保留创建集群时生成的证书；
    - 从第二次轮转开始，CCE会保留老证书一段时间，默认24小时。用户可以通过当前参数配置保留的时间。
    
    **约束限制：**
    不涉及
    **取值范围：**
    0-8784（小时）
    **默认取值：**
    24（小时）
```

## 请求示例

1. 执行 `hcloud CCE RotateClusterCredentials/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE RotateClusterCredentials/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "certContent": {
      "ca": "value",
      "cert": "value",
      "privateKey": "value"
    },
    "certificateExpirationTime": 1,
    "component": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE RotateClusterCredentials/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobid
    string    **参数解释：**
     提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobid": "2ec9b78d-9368-46f3-8f29-d1a95622a568"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
