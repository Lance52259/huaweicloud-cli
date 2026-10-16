# ListChildProxyRepositoriesList

根据仓库ID获取指定聚合仓的仓库代理列表，包含仓库状态、类型、地址和访问路径白名单等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/repositories/proxy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repo_id
    required    string    query    **参数解释**:
    仓库id，格式为{region}_{domainId}_{format}_{sequence}。可以从私有依赖库首页->仓库概览->仓库地址 url 中获取，最后两个"/"中间的字符串即为仓库id。
    **约束限制**:
    不涉及。
    **取值范围**:
    根据仓库id格式中region, domainId需要为有效值，format有效值为:npm|go|pypi|rpm|composer|maven|debian|conan|nuget|docker2|cocoapods|ohpm|generic|helm|conda, sequence取值根据套餐不同有不同上限值。
    **默认取值**:
    不涉及。
  --type
    optional    string    query    **参数解释**:
    type。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsArtifact ListChildProxyRepositoriesList --cli-profile=profileName --repo_id=value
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
  result.[N]
    array<string>    **参数解释**:
    仓库列表。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "created_time": "string",
      "created_user_id": "string",
      "created_user_name": "string",
      "default_deploy_repository": "string",
      "deployment_policy": "string",
      "description": "string",
      "disable": true,
      "display_name": "string",
      "domain_id": "string",
      "excludes_pattern": "string",
      "format": "string",
      "includes_pattern": "**/*",
      "migrate_flag": 0,
      "modified_time": "string",
      "modified_user_id": "string",
      "modified_user_name": "string",
      "name": "string",
      "nexu_repo": true,
      "npm": "string",
      "package_type": "string",
      "parent_repo_name": "string",
      "password": "string",
      "policy": "string",
      "project_id": "string",
      "proxy": "string",
      "pypi_registry_url": "string",
      "region": "string",
      "release": "string",
      "release_status": "string",
      "remote_auth": "string",
      "remote_url": "string",
      "repositories": "string",
      "repository_ids": "string",
      "repository_name": "string",
      "scope": 0,
      "share_right": "string",
      "snapshot": "string",
      "snapshot_status": "string",
      "status": "string",
      "tab_id": "string",
      "type": "string",
      "uri": "string",
      "url": "string",
      "user_name": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
