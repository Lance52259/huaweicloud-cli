# CreateKubernetesClusterCert

该API用于获取指定集群的访问证书信息。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/clustercert`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --duration
    optional    integer    body    **参数解释：**
    集群证书有效时间。
    **约束限制：**
    duration和expire_at参数至少需要指定一个，若同时指定则以expire_at参数为准。
    **取值范围：**
    最小值为1天，最大值为5年，因此取值范围为1-1827（以天为单位，实际上限取决于5年内闰年的数量，例如5年内存在一个闰年则上限为1826天）；若填-1则为最大值5年
    **默认取值：**
    不涉及
  --expire_at
    optional    string    body    **参数解释：**
    集群证书到期时间。
    **约束限制：**
    duration和expire_at参数至少需要指定一个，若同时指定则以expire_at参数为准。
    **取值范围：**
    证书到期时间须在当前时间后15分钟至5年之间，参数格式为：2025-01-01 16:00:00 +0000 UTC。
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CCE CreateKubernetesClusterCert/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释**：
    API类型
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    Config
  apiVersion
    string    **参数解释**：
    API版本
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    v1
  preferences
    object    **参数解释**：
    当前未使用该字段
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    默认为空
  clusters.[N].name
    string    **参数解释**：
    集群名字。
    **约束限制**：
    不涉及
    **取值范围**：
    - internalCluster：私网访问的集群
    - externalCluster：公网访问的集群
    
    **默认取值**：
    - 若不存在publicIp（虚拟机弹性IP），则集群列表的集群数量为1，该字段值为“internalCluster”。
    - 若存在publicIp，则集群列表的集群数量大于1，所有扩展的cluster的name的值为“externalCluster”。
  clusters.[N].cluster.server
    string    **参数解释**：
    上下文user信息
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  clusters.[N].cluster.certificate-authority-data
    string    **参数解释**：
    证书授权数据
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  clusters.[N].cluster.insecure-skip-tls-verify
    boolean    **参数解释**：
    不校验服务端证书
    **约束限制**：
    不涉及
    **取值范围**：
    - true：跳过校验服务端证书
    - false：校验服务端证书
    
    **默认取值**：
    在 cluster 类型为 externalCluster 时，该值为 true。
  users.[N].name
    string    **参数解释**：
    名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    user
  users.[N].user.client-certificate-data
    string    **参数解释**：
    客户端证书。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  users.[N].user.client-key-data
    string    **参数解释**：
    包含来自TLS客户端密钥文件的PEM编码数据。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  contexts.[N].name
    string    **参数解释**：
    上下文的名称。
    **约束限制**：
    不涉及
    **取值范围**：
    - internal：私网访问
    - external：公网访问
    
    **默认取值**：
    - 若不存在publicIp（虚拟机弹性IP），则集群列表的集群数量为1，该字段值为“internal”。
    - 若存在publicIp，则集群列表的集群数量大于1，所有扩展的context的name的值为“external”。
  contexts.[N].context.cluster
    string    **参数解释**：
    上下文cluster信息
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  contexts.[N].context.user
    string    **参数解释**：
    上下文user信息
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  current-context
    string    **参数解释**：
    当前上下文
    **约束限制**：
    不涉及
    **取值范围**：
    - external：公网访问 
    - internal：私网访问
    
    **默认取值**：
    - 若存在publicIp（虚拟机弹性IP）时为 external。
    - 若不存在publicIp为 internal。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "clusters": [
    {
      "cluster": {
        "certificate-authority-data": "Q2VydGlmaWNhdGU6******FTkQgQ0VSVElGSUNBVEUtLS0tLQo=",
        "server": "https://192.168.1.7:5443"
      },
      "name": "internalCluster"
    }
  ],
  "contexts": [
    {
      "context": {
        "cluster": "internalCluster",
        "user": "user"
      },
      "name": "internal"
    }
  ],
  "current-context": "internal",
  "kind": "Config",
  "preferences": {},
  "users": [
    {
      "name": "user",
      "user": {
        "client-certificate-data": "LS0tLS1CRUdJTiBDR******QVRFLS0tLS0K",
        "client-key-data": "LS0tLS1CRUdJTi******BLRVktLS0tLQo="
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
