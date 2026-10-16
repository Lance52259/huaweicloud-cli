# UpdateSecurityGroupPolicy

更新安全组策略(云原生网络模型)。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/container-network/{{cluster_id}}/{{namespace}}/security-group-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**
    Kubernetes集群的唯一标识，用于指定更新安全组策略所属的集群
    **约束限制**
    需确保集群已接入HSS服务，且账号拥有该集群的操作权限
    **取值范围**
    字符长度1-64位，支持字母、数字、短横线（-）、下划线（_）
    **默认取值**
    无
  --namespace
    required    string    path    **参数解释**
    Kubernetes集群内的命名空间标识，用于隔离不同命名空间下的安全组策略
    **约束限制**
    命名空间需已存在于指定集群中，否则返回资源不存在错误
    **取值范围**
    字符长度1-63位，支持字母、数字、短横线（-），且不能以短横线开头或结尾
    **默认取值**
    无
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --policy_id
    required    string    body    **参数解释**
    安全组策略的唯一标识，用于指定待更新的目标安全组策略
    **约束限制**
    需确保该策略已存在于指定集群和命名空间下，否则返回策略不存在错误
    **取值范围**
    字符长度1-64位，支持UUID格式（32位十六进制字符，含4个短横线分隔）
    **默认取值**
    无
  --security_groups.[N].security_group_id
    required    string    body    **参数解释**
    云原生网络模型中安全组的唯一标识，用于关联具体安全组到策略
    **约束限制**
    安全组需与集群处于同一VPC网络，否则关联失败
    **取值范围**
    字符长度1-64位，支持字母、数字、短横线（-）、下划线（_）
    **默认取值**
    无
  --policy_name
    optional    string    body    **参数解释**
    安全组策略的名称，用于标识策略用途，更新时可修改该名称
    **约束限制**
    名称不能包含特殊字符（如@、#、$等），且同一命名空间下策略名称建议唯一
    **取值范围**
    字符长度1-64位，支持中文、英文、数字、短横线（-）、下划线（_）
    **默认取值**
    无，不修改策略名称
  --security_groups.[N].security_group_description
    optional    string    body    **参数解释**
    安全组的描述信息，用于记录安全组的用途、权限范围等备注
    **约束限制**
    描述内容不能包含HTML标签等特殊字符
    **取值范围**
    字符长度0-256位，支持中文、英文、数字、常用标点符号及空格
    **默认取值**
    无，不修改安全组描述（若原有描述为空则保持为空）
  --security_groups.[N].security_group_name
    optional    string    body    **参数解释**
    安全组的名称，用于辅助标识安全组，仅作展示用途
    **约束限制**
    若传入该参数，需与security_group_id对应的安全组名称一致，否则可能导致展示异常（不影响功能）
    **取值范围**
    字符长度1-64位，支持中文、英文、数字、短横线（-）、下划线（_）
    **默认取值**
    无，默认使用安全组ID对应的系统名称
```

## 请求示例

1. 执行 `hcloud HSS UpdateSecurityGroupPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateSecurityGroupPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy_id": "value",
    "policy_name": "value",
    "security_groups": [
      {
        "security_group_description": "value",
        "security_group_id": "value",
        "security_group_name": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "namespace": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateSecurityGroupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
