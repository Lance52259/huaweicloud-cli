# ListMavenList

查询Maven仓库列表，包含仓库状态、类型、地址和访问路径白名单等信息。支持根据项目ID和仓库ID等参数进行过滤。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/maven/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access
    optional    string    query    **参数解释**:
    权限过滤设置，允许过滤读(r)和读写(rw)权限。
    **约束限制**:
    不涉及。
    **取值范围**:
    r or rw。
    **默认取值**:
    r。
  --default
    optional    boolean    query    **参数解释**:
    是否返回默认仓库。
    **约束限制**:
    不涉及。
    **取值范围**:
    true or false。
    **默认取值**:
    false。
  --policy
    optional    string    query    **参数解释**:
    仓库类型：snapshot 或 release。
    **约束限制**:
    不涉及。
    **取值范围**:
    snapshot or releases。
    **默认取值**:
    不涉及。
  --project_id
    optional    string    query    **参数解释**:
    项目ID，可以从调用API处获取，也可以从控制台获取。获取方式请参考[获取项目ID](CloudArtifact_api_0015.xml)。
    **约束限制**:
    只能由英文字母、数字组成，且长度为32个字符。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --repo_ids
    optional    string    query    **参数解释**:
    仓库id，多个仓库id用英文逗号间隔。仓库id格式为{region}_{domainId}_{format}_{sequence}。可以从私有依赖库首页->仓库概览->仓库地址 url 中获取，最后两个"/"中间的字符串即为仓库id。
    **约束限制**:
    不涉及。
    **取值范围**:
    最大长度512。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ListMavenList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ListMavenList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "access": "value",
    "default": true,
    "policy": "value",
    "project_id": "value",
    "repo_ids": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListMavenList --cli-profile=profileName --cli-jsonInput=request.json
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
