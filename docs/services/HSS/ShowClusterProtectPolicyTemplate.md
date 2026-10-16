# ShowClusterProtectPolicyTemplate

查询集群防护策略模板。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/clusters/protection-policy-templates/{{policy_template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_template_id
    required    string    path    策略模板ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
```

## 请求示例

```bash
hcloud HSS ShowClusterProtectPolicyTemplate --cli-profile=profileName --project_id=value --policy_template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**:
    模板ID
    **取值范围**:
    字符长度0-128
  template_name
    string    **参数解释**:
    模板名称
    **取值范围**:
    字符长度1-255
  template_type
    string    **参数解释**:
    模板类型
    **取值范围**:
    字符长度1-16
  description
    string    **参数解释**:
    描述
    **取值范围**:
    字符长度0-2048
  target_kind
    string    **参数解释**:
    策略模板应用资源类型，多个资源类型通过分号分隔连接
    **取值范围**:
    字符长度1-255
  tag
    string    **参数解释**:
    标签
    **取值范围**:
    字符长度0-2048
  level
    string    **参数解释**:
    推荐级别
    **取值范围**:
    字符长度1-6
  constraint_template
    string    **参数解释**:
    策略模板内容
    **取值范围**:
    字符长度1-65535
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "constraint_template": "xxx",
  "description": "string",
  "id": "string",
  "level": "string",
  "tag": "string",
  "target_kind": "Deployment;ReplicaSet;CronJob",
  "template_name": "string",
  "template_type": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
