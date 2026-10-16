# ListAccessPolicy

该API用于获取访问策略列表。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/access-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cluster_id
    optional    string    query    **参数解释：**
    集群ID，仅返回与该集群相关的授权项。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CCE ListAccessPolicy/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释：**
    API类型。
    **约束限制：**
    该值不可修改。
    **取值范围：**
    不涉及
    **默认取值：**
    List
  apiVersion
    string    **参数解释：**
    API版本。
    **约束限制：**
    该值不可修改。
    **取值范围：**
    不涉及
    **默认取值：**
    v3
  accessPolicyList.[N].kind
    string    **参数解释：**
    API类型。
    **约束限制：**
    该值不可修改。
    **取值范围：**
    不涉及
    **默认取值：**
    AccessPolicy
  accessPolicyList.[N].apiVersion
    string    **参数解释：**
    API版本。
    **约束限制：**
    该值不可修改。
    **取值范围：**
    不涉及
    **默认取值：**
    v3
  accessPolicyList.[N].name
    string    **参数解释：**
    访问策略名称。
    **约束限制：**
    以小写字母开头，由小写字母、数字、中划线(-)、点(.)组成，长度范围1-56位，且不能以中划线(-)结尾。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  accessPolicyList.[N].policyId
    string    **参数解释：**
    权限ID。
    **约束限制：**
    系统自动生成，该值不可修改。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  accessPolicyList.[N].clusters.[N]
    array<string>    **参数解释：**
    集群ID的列表，允许使用通配符（“\*”），表示所有集群。
    **约束限制：**
    当前最多支持同时授权200个集群。
    **取值范围：**
    \["\*"\]或者集群ID列表。
    **默认取值：**
    不涉及
  accessPolicyList.[N].accessScope.namespaces.[N]
    array<string>    **参数解释：**
    集群命名空间的列表，允许使用通配符（“\*”），表示所有命名空间。当选择了不同集群时，命名空间的列表可以为多个集群的集合，在转化成RBAC策略时，会自动判断集群下的命名空间是否存在。
    **约束限制：**
    当前最多支持同时授权500个命名空间。
    **取值范围：**
    \["\*"\]或者集群命名空间列表。
    **默认取值：**
    不涉及
  accessPolicyList.[N].policyType
    string    **参数解释：**
    权限类型。
    **约束限制：**
    不涉及
    **取值范围：**
    - CCEClusterAdminPolicy：管理员权限
    - CCEAdminPolicy：运维权限
    - CCEEditPolicy：开发权限
    - CCEViewPolicy：只读权限
    
    **默认取值：**
    不涉及
  accessPolicyList.[N].principal.type
    string    **参数解释：**
    授权对象的类型。
    **约束限制：**
    不涉及
    **取值范围：**
    - user：用户
    - group：用户组
    - agency：委托账号
    
    **默认取值：**
    不涉及
  accessPolicyList.[N].principal.ids.[N]
    array<string>    **参数解释：**
    授权对象ID列表，根据授权对象的类型，用户、用户组和委托账号，填入对应的ID。
    **约束限制：**
    当前最多支持同时授权500个用户/用户组。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  accessPolicyList.[N].createTime
    string    **参数解释：**
    创建时间。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  accessPolicyList.[N].updateTime
    string    **参数解释：**
    更新时间。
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
"kind: List\napiVersion: v3\naccessPolicyList:\n  - kind: AccessPolicy\n    apiVersion: v3\n    name: test-access-policy\n    policyId: 402358e8-2e3a-4531-bae7-fe9cba14d0d1\n    clusters:\n      - \"*\"\n    accessScope:\n      namespaces:\n        - \"*\"\n    policy: CCEAdminPolicy\n    principal:\n      type: user\n      ids:\n        - '069fcc2116c347b89869eae3cdxxxxxx1'\n        - '069fcc2116c347b89869eae3cdxxxxxx2'\n    createTime: ''\n    updateTime: ''"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
