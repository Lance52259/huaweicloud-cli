# ListSecurityGroups

查询企业项目下所有的安全组列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container-network/security-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
```

## 请求示例

```bash
hcloud HSS ListSecurityGroups --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].security_group_id
    string    **参数解释**
    云原生网络模型中安全组的唯一标识，用于关联具体安全组到策略
    **约束限制**
    安全组需与集群处于同一VPC网络，否则关联失败
    **取值范围**
    字符长度1-64位，支持字母、数字、短横线（-）、下划线（_）
    **默认取值**
    无
  [N].security_group_name
    string    **参数解释**
    安全组的名称，用于辅助标识安全组，仅作展示用途
    **约束限制**
    若传入该参数，需与security_group_id对应的安全组名称一致，否则可能导致展示异常（不影响功能）
    **取值范围**
    字符长度1-64位，支持中文、英文、数字、短横线（-）、下划线（_）
    **默认取值**
    无，默认使用安全组ID对应的系统名称
  [N].security_group_description
    string    **参数解释**
    安全组的描述信息，用于记录安全组的用途、权限范围等备注
    **约束限制**
    描述内容不能包含HTML标签等特殊字符
    **取值范围**
    字符长度0-256位，支持中文、英文、数字、常用标点符号及空格
    **默认取值**
    无，不修改安全组描述（若原有描述为空则保持为空）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "security_group_description": "通用Web服务器，默认放通22、3389、80、443端口和ICMP协议。 适用于需要远程登录、公网ping及用于网站服务的云服务器场景。",
    "security_group_id": "03b46bce-b0b7-42d3-992d-ddfb567106f0",
    "security_group_name": "sg-4a7d"
  },
  {
    "security_group_description": "通用Web服务器，默认放通22、3389、80、443端口和ICMP协议。 适用于需要远程登录、公网ping及用于网站服务的云服务器场景。",
    "security_group_id": "090cef69-1b90-4f86-9e10-ba593811fcf4",
    "security_group_name": "sg-df44"
  },
  {
    "security_group_description": "默认放通22、3389、80、443端口和ICMP协议。适用于需要远程登录、公网ping及用于网站服务的云服务器场景。",
    "security_group_id": "110a7b73-7fae-4c28-bae8-535f6a853613",
    "security_group_name": "hss-test-block"
  },
  {
    "security_group_description": "The security group is created by CCE cluster c0276ccf-aaf4-11ee-9d4a-0255ac100b0f for the node",
    "security_group_id": "11e58259-ee22-4cc7-9f67-73e49d670d43",
    "security_group_name": "test111-cce-node-5i32n"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
