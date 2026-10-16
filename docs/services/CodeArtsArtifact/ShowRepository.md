# ShowRepository

查询单个仓库详细信息，会去统计仓库下的制品数量

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/{{repo_id}}/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --repo_id
    required    string    path    仓库id
  --tenant_id
    required    string    path    租户id
  --region
    optional    string    query    服务区
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowRepository --cli-profile=profileName --project_id=value --repo_id=value --tenant_id=value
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
  result.id
    string    **参数解释**：
    ID。
    **取值范围**：
    不涉及。
  result.status
    string    **参数解释**：
    仓库状态。
    **取值范围**：
    - active：正常。
    - delete：删除。
    - disabled：无效。
    - view：可浏览。
    - trash：废弃。
  result.domainId
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  result.region
    string    **参数解释**：
    区域。
    **取值范围**：
    不涉及。
  result.createdTime
    string    **参数解释**：
    创建时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.modifiedTime
    string    **参数解释**：
    修改时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.createdUserId
    string    **参数解释**：
    创建人ID。
    **取值范围**：
    不涉及。
  result.createdUserName
    string    **参数解释**：
    创建人名称。
    **取值范围**：
    不涉及。
  result.modifiedUserId
    string    **参数解释**：
    修改人ID。
    **取值范围**：
    不涉及。
  result.modifiedUserName
    string    **参数解释**：
    修改人名称。
    **取值范围**：
    不涉及。
  result.name
    string    **参数解释**：
    仓库ID。
    **取值范围**：
    不涉及。
  result.disable
    boolean    **参数解释**：
    是否禁用。
    **取值范围**：
    不涉及。
  result.format
    string    **参数解释**：
    制品类型。
    **取值范围**：
    - maven
    - maven2
    - npm
    - go
    - pypi
    - rpm
    - composer
    - debian
    - conan
    - nuget
    - docker2
    - cocoapods
    - ohpm
    - generic
    - helm
    - conda
    - huggingfaceml
  result.repoType
    string    **参数解释**：
    仓库类型。
    **取值范围**：
    - hosted：本地仓库。
    - remote：代理仓库。
    - virtual：虚拟仓库。
  result.policy
    string    **参数解释**：
    仓库策略。
    **取值范围**：
    - release：正式仓库。
    - snapshot：快照仓库。
  result.tabId
    string    **参数解释**：
    用于标记一对Maven仓库(release、snapshot)，相同的tab_id即为一对Maven仓库。
    **取值范围**：
    不涉及。
  result.repositoryName
    string    **参数解释**：
    仓库名称。
    **取值范围**：
    不涉及。
  result.displayName
    string    **参数解释**：
    展示的仓库名称。
    **取值范围**：
    不涉及。
  result.description
    string    **参数解释**：
    仓库描述。
    **取值范围**：
    不涉及。
  result.projectId
    string    **参数解释**：
    项目id。
    **取值范围**：
    不涉及。
  result.includesPattern
    string    **参数解释**：
    路径包含规则。
    **取值范围**：
    不涉及。
  result.deploymentPolicy
    string    **参数解释**：
    覆盖策略。
    **取值范围**：
    不涉及。
  result.shareRight
    string    **参数解释**：
    共享权限级别。
    **取值范围**：
    PROJECT
  result.url
    string    **参数解释**：
    仓库地址。
    **取值范围**：
    不涉及。
  result.packageType
    string    **参数解释**：
    制品类型。
    **取值范围**：
    - maven
    - maven2
    - npm
    - go
    - pypi
    - rpm
    - composer
    - debian
    - conan
    - nuget
    - docker2
    - cocoapods
    - ohpm
    - generic
    - helm
    - conda
    - huggingfaceml
  result.storageSummaryInfo.filesCount
    integer    **参数解释**：
    文件总数。
     **取值范围**：
    不涉及。
  result.storageSummaryInfo.usedSpace
    string    **参数解释**：
    占用空间。
     **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "createdTime": "string",
    "createdUserId": "string",
    "createdUserName": "string",
    "deploymentPolicy": "string",
    "description": "string",
    "disable": true,
    "displayName": "string",
    "domainId": "string",
    "format": "string",
    "id": "string",
    "includesPattern": "string",
    "modifiedTime": "string",
    "modifiedUserId": "string",
    "modifiedUserName": "string",
    "name": "string",
    "packageType": "string",
    "policy": "string",
    "projectId": "string",
    "region": "string",
    "repoType": "string",
    "repositoryName": "string",
    "shareRight": "string",
    "status": "string",
    "storageSummaryInfo": {
      "filesCount": 0,
      "usedSpace": "string"
    },
    "tabId": "string",
    "url": "string"
  },
  "status": "success",
  "trace_id": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
