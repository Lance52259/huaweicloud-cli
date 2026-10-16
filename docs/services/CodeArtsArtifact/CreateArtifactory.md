# CreateArtifactory

创建非maven仓库

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`POST /cloudartifact/v5/artifact/`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --format
    required    string    body    仓库格式
  --includes_pattern
    required    string    body    路径白名单
  --repository_name
    required    string    body    仓库名称
  --type
    required    string    body    仓库类型
  --description
    optional    string    body    仓库描述
  --project_id
    optional    string    body    项目id
  --share_right
    optional    string    body    共享策略
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact CreateArtifactory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact CreateArtifactory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "format": "value",
    "includes_pattern": "value",
    "project_id": "value",
    "repository_name": "value",
    "share_right": "value",
    "type": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact CreateArtifactory --cli-profile=profileName --cli-jsonInput=request.json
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
  result.artifactory.status
    string    **参数解释**：
    仓库状态。
    **取值范围**：
    - active：正常。
    - delete：删除。
    - disabled：无效。
    - view：可浏览。
    - trash：废弃。
  result.artifactory.domainId
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  result.artifactory.region
    string    **参数解释**：
    区域。
    **取值范围**：
    不涉及。
  result.artifactory.createdTime
    string    **参数解释**：
    创建时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.artifactory.modifiedTime
    string    **参数解释**：
    修改时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.artifactory.createdUserId
    string    **参数解释**：
    创建人ID。
    **取值范围**：
    不涉及。
  result.artifactory.createdUserName
    string    **参数解释**：
    创建人名称。
    **取值范围**：
    不涉及。
  result.artifactory.modifiedUserId
    string    **参数解释**：
    修改人ID。
    **取值范围**：
    不涉及。
  result.artifactory.modifiedUserName
    string    **参数解释**：
    修改人名称。
    **取值范围**：
    不涉及。
  result.artifactory.name
    string    **参数解释**：
    仓库ID。
    **取值范围**：
    不涉及。
  result.artifactory.disable
    boolean    **参数解释**：
    是否禁用。
    **取值范围**：
    不涉及。
  result.artifactory.format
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
  result.artifactory.type
    string    **参数解释**：
    仓库类型。
    **取值范围**：
    - hosted：本地仓库。
    - remote：代理仓库。
    - virtual：虚拟仓库。
  result.artifactory.policy
    string    **参数解释**：
    仓库策略。
    **取值范围**：
    - release：正式仓库。
    - snapshot：快照仓库。
  result.artifactory.tabId
    string    **参数解释**：
    用于标记一对Maven仓库(release、snapshot)，相同的tab_id即为一对Maven仓库。
    **取值范围**：
    不涉及。
  result.artifactory.repositoryName
    string    **参数解释**：
    仓库名称。
    **取值范围**：
    不涉及。
  result.artifactory.displayName
    string    **参数解释**：
    展示的仓库名称。
    **取值范围**：
    不涉及。
  result.artifactory.description
    string    **参数解释**：
    仓库描述。
    **取值范围**：
    不涉及。
  result.artifactory.snapshot
    string    **参数解释**：
    snapshot仓库名称,release和snapshot至少二选一。
    **取值范围**：
    不涉及。
  result.artifactory.release
    string    **参数解释**：
    release仓库名称,release和snapshot至少二选一。
    **取值范围**：
    不涉及。
  result.artifactory.npm
    string    **参数解释**：
    npm。
    **取值范围**：
    不涉及。
  result.artifactory.snapshotStatus
    string    **参数解释**：
    快照仓库状态。
    **取值范围**：
    不涉及。
  result.artifactory.releaseStatus
    string    **参数解释**：
    正式仓库状态。
    **取值范围**：
    不涉及。
  result.artifactory.projectId
    string    **参数解释**：
    项目id。
    **取值范围**：
    不涉及。
  result.artifactory.includesPattern
    string    **参数解释**：
    路径包含规则。
    **取值范围**：
    不涉及。
  result.artifactory.repositoryIds.[N]
    array<string>    **参数解释**：
    仓库ID列表。
    **取值范围**：
    不涉及。
  result.artifactory.uri
    string    **参数解释**：
    uri。
    **取值范围**：
    不涉及。
  result.artifactory.deploymentPolicy
    string    **参数解释**：
    覆盖策略。
    **取值范围**：
    不涉及。
  result.artifactory.repositories.[N]
    array<string>    **参数解释**：
    仓库列表。
    **取值范围**：
    不涉及。
  result.artifactory.parentRepoName
    string    **参数解释**：
    父仓库名。
    **取值范围**：
    不涉及。
  result.artifactory.userName
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  result.artifactory.password
    string    **参数解释**：
    密码。
    **取值范围**：
    不涉及。
  result.artifactory.remoteUrl
    string    **参数解释**：
    代理仓地址。
    **取值范围**：
    不涉及。
  result.artifactory.defaultDeployRepository
    string    **参数解释**：
    默认仓库。
    **取值范围**：
    不涉及。
  result.artifactory.remoteType
    string    **参数解释**：
    代理仓类型。
    **取值范围**：
    - public：公共代理仓；
    - customize：用户自定义代理仓。
  result.artifactory.proxy
    string    **参数解释**：
    代理。
    **取值范围**：
    不涉及。
  result.artifactory.allowAnonymous
    boolean    **参数解释**：
    是否允许匿名下载。
    **取值范围**：
    不涉及。
  result.artifactory.autoCleanSnapshot
    boolean    **参数解释**：
    是否自动清理快照版本。
    **取值范围**：
    不涉及。
  result.artifactory.snapshotAliveDays
    string    **参数解释**：
    快照版本有效期，单位：天。
    **取值范围**：
    不涉及。
  result.artifactory.maxUniqueSnapshots
    string    **参数解释**：
    最大快照数。
    **取值范围**：
    不涉及。
  result.artifactory.shareRight
    string    **参数解释**：
    共享权限级别。
    **取值范围**：
    PROJECT
  result.artifactory.nexuRepo
    boolean    **参数解释**：
    是否nexus仓库。
    **取值范围**：
    不涉及。
  result.artifactory.url
    string    **参数解释**：
    仓库地址。
    **取值范围**：
    不涉及。
  result.artifactory.packageType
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "artifactory": {
      "allowAnonymous": true,
      "autoCleanSnapshot": true,
      "createdTime": "string",
      "createdUserId": "string",
      "createdUserName": "string",
      "defaultDeployRepository": "string",
      "deploymentPolicy": "string",
      "description": "string",
      "disable": true,
      "displayName": "string",
      "domainId": "string",
      "format": "string",
      "includesPattern": "string",
      "maxUniqueSnapshots": "string",
      "modifiedTime": "string",
      "modifiedUserId": "string",
      "modifiedUserName": "string",
      "name": "string",
      "nexuRepo": true,
      "npm": "string",
      "packageType": "string",
      "parentRepoName": "string",
      "password": "string",
      "policy": "string",
      "projectId": "string",
      "proxy": "string",
      "region": "string",
      "release": "string",
      "releaseStatus": "string",
      "remoteType": "string",
      "remoteUrl": "string",
      "repositories": [
        "string"
      ],
      "repositoryIds": [
        "string"
      ],
      "repositoryName": "string",
      "shareRight": "string",
      "snapshot": "string",
      "snapshotAliveDays": "string",
      "snapshotStatus": "string",
      "status": "string",
      "tabId": "string",
      "type": "string",
      "uri": "string",
      "url": "string",
      "userName": "string"
    }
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
