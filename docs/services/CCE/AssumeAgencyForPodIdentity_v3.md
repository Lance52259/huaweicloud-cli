# AssumeAgencyForPodIdentity

该API用于通过ServiceAccount token来assume获取ServiceAccount所关联的pod-identity关联中绑定的IAM委托凭据。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/assume-agency-for-pod-identity`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --token
    required    string    body    **参数解释：**
    pod-identity关联所绑定的ServiceAccount token。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    无
```

## 请求示例

```bash
hcloud CCE AssumeAgencyForPodIdentity/v3 --cli-profile=profileName --project_id=value --cluster_id=value --token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  assumedAgency.urn
    string    **参数解释**：
    委托的唯一身份标识信息，形如： sts::{account_id}::assumed-agency:{agency_name}/{agency_session_name}
    **约束限制**：
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  assumedAgency.id
    string    **参数解释：**
    委托的id属性，形如： {agency_id}:{agency_session_name}
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  audience
    string    **参数解释：**
    凭据签发时传入的audience属性，通过pod-identity关联获取委托凭据的场景下，该值固定为 service.cce.pods。 该属性只在pod-identity关联绑定信任委托时返回
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  credentials.accessKeyId
    string    **参数解释**：
    临时安全凭证的AK
    **约束限制**：
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  credentials.secretAccessKey
    string    **参数解释：**
    临时安全凭证的SK
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  credentials.securityToken
    string    **参数解释**：
    临时安全凭证的security_token
    **约束限制**：
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  credentials.expiration
    string    **参数解释：**
    临时安全凭证的失效时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  podIdentityAssociationId
    string    **参数解释：**
    委托凭据所属的pod-identity关联id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  subject.namespace
    string    **参数解释**：
    ServiceAccount所属的命名空间
    **约束限制**：
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  subject.serviceAccount
    string    **参数解释：**
    ServiceAccount名称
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
  "assumedAgency": {
    "id": "011e7f329d2241e981a3d63bexxxxxx5:cce-{cluster_id}-{pod_id}-{random_UUID}",
    "urn": "sts::27680d67da6b47eb82d00a1a1xxxxxx5::assumed-agency:example-agency/cce-{cluster_id}-{pod_id}-{random_UUID}"
  },
  "audience": "service.cce.pods",
  "credentials": {
    "accessKeyId": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secretAccessKey": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "securityToken": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  },
  "podIdentityAssociationId": "402358e8-2e3a-4531-bae7-fe9cbxxxxxx1",
  "subject": {
    "namespace": "example-namespace",
    "serviceAccount": "example-serviceaccount"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
