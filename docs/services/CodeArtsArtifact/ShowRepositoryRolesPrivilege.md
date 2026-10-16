# ShowRepositoryRolesPrivilege

根据仓库ID查询指定仓库的权限，包含各角色对该仓库的权限信息。当用户需要指定仓库的指定权限时，可调用该接口查看需要授权的角色。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/repositories/{{project_id}}/{{repo_id}}/privileges`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --x-language
    optional    string    header    **参数解释**:
    语言类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    可选值：zh-cn,en-us。
    **默认取值**:
    zh-cn。
  --repo_id
    required    string    path    **参数解释**:
    仓库id。可在私有库仓库**概览**界面查看。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowRepositoryRolesPrivilege --cli-profile=profileName --project_id=value --repo_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.$role_name.[N].role_id
    string    **参数解释**:
    角色id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.$role_name.[N].role_name
    string    **参数解释**:
    角色名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.$role_name.[N].role_chinese_name
    string    **参数解释**:
    角色中文名。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.$role_name.[N].project_id
    string    **参数解释**:
    项目id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.$role_name.[N].area_service_id
    string    **参数解释**:
    地域服务id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.$role_name.[N].granted_object_path
    string    **参数解释**:
    授权对象路径。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.$role_name.[N].granted_object_type_id
    string    **参数解释**:
    授权对象id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.$role_name.[N].operations
    string    **参数解释**:
    操作权限，多个权限以英文逗号隔开。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.$role_name.[N].operations_index.[N]
    array<integer>    **参数解释**:
    操作权限索引。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "string",
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
