# ShowProjectList

查询项目管理关联仓库

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/maven/repository/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    query    项目id
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowProjectList --cli-profile=profileName --project_id=value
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
  result.[N].id
    string    **参数解释**：
    序号。
    **取值范围**：
    不涉及。
  result.[N].name
    string    **参数解释**：
    仓库ID。
    **取值范围**：
    不涉及。
  result.[N].description
    string    **参数解释**：
    仓库描述。
    **取值范围**：
    不涉及。
  result.[N].createdTime
    string    **参数解释**：
    创建时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.[N].createdUserId
    string    **参数解释**：
    创建人ID。
    **取值范围**：
    不涉及。
  result.[N].createdUserName
    string    **参数解释**：
    创建人名称。
    **取值范围**：
    不涉及。
  result.[N].modifiedTime
    string    **参数解释**：
    修改时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.[N].modifiedUserId
    string    **参数解释**：
    修改人ID。
    **取值范围**：
    不涉及。
  result.[N].modifiedUserName
    string    **参数解释**：
    修改人名称。
    **取值范围**：
    不涉及。
  result.[N].format
    string    **参数解释**：
    制品类型。
    **取值范围**：
    maven2|docker|npm|go|pypi|rpm|composer|debian|conan|nuget|docker2|cocoapods|ohpm|generic。
  result.[N].repoType
    string    **参数解释**：
    仓库类型。
    **取值范围**：
    - hosted：本地仓库。
    - remote：代理仓库。
    - virtual：虚拟仓库。
  result.[N].includesPattern
    string    **参数解释**：
    路径包含规则。
    **取值范围**：
    不涉及。
  result.[N].excludesPattern
    string    **参数解释**：
    路径排除规则。
    **取值范围**：
    不涉及。
  result.[N].url
    string    **参数解释**：
    仓库地址。
    **取值范围**：
    不涉及。
  result.[N].storageSummaryInfo
    string    **参数解释**：
    storageSummaryInfo。
    **取值范围**：
    不涉及。
  result.[N].projectId
    string    **参数解释**：
    项目id。
    **取值范围**：
    不涉及。
  result.[N].shareRight
    string    **参数解释**：
    共享权限级别。
    **取值范围**：
    PROJECT。
  result.[N].deploymentPolicy
    string    **参数解释**：
    覆盖策略。
    **取值范围**：
    不涉及。
  result.[N].repositoryName
    string    **参数解释**：
    仓库名称。
    **取值范围**：
    不涉及。
  result.[N].displayName
    string    **参数解释**：
    仓库展示名称。
    **取值范围**：
    不涉及。
  result.[N].policy
    string    **参数解释**：
    仓库策略。
    **取值范围**：
    - release：正式仓库。
    - snapshot：快照仓库。
  result.[N].tabId
    string    **参数解释**：
    用于标记一对Maven仓库(release、snapshot)，相同的tab_id即为一对Maven仓库。
    **取值范围**：
    不涉及。
  result.[N].status
    string    **参数解释**：
    仓库状态。
    **取值范围**：
    - active：正常。
    - delete：删除。
    - disabled：无效。
    - view：可浏览。
    - trash：废弃。
  result.[N].domainId
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  result.[N].region
    string    **参数解释**：
    区域。
    **取值范围**：
    不涉及。
  result.[N].uri
    string    **参数解释**：
    URI。
    **取值范围**：
    不涉及。
  result.[N].disable
    boolean    **参数解释**：
    仓库是否禁用。
    **取值范围**：
    - true：是。
    - false：否。
  result.[N].packageType
    string    **参数解释**：
    制品类型。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "createdTime": "string",
      "createdUserId": "string",
      "createdUserName": "string",
      "deploymentPolicy": "string",
      "description": "string",
      "disable": true,
      "displayName": "string",
      "domainId": "string",
      "excludesPattern": "string",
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
      "storageSummaryInfo": "string",
      "tabId": "string",
      "uri": "string",
      "url": "string"
    }
  ],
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
