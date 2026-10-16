# ListAllRepositories

查询仓库详情，不会去统计仓库下的制品数量

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tenant_id
    required    string    path    租户id
  --format
    optional    string    query    仓库格式
  --format_list
    optional    string    query    仓库格式列表
  --group_id
    optional    string    query    组id
  --in_project
    optional    boolean    query    是否在项目中
  --is_need_paging
    optional    boolean    query    是否需要分页
  --is_recycle_bin
    optional    boolean    query    是否是回收站文件
  --page_no
    optional    integer    query    页码
  --page_size
    optional    integer    query    每页大小
  --qname
    optional    string    query    查询内容
  --sort
    optional    string    query    排序类型
  --type
    optional    string    query    仓库类型
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ListAllRepositories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ListAllRepositories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "tenant_id": "value"
  },
  "query": {
    "format": "value",
    "format_list": "value",
    "group_id": "value",
    "in_project": true,
    "is_need_paging": true,
    "is_recycle_bin": true,
    "page_no": 1,
    "page_size": 1,
    "qname": "value",
    "sort": "value",
    "type": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListAllRepositories --cli-profile=profileName --cli-jsonInput=request.json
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
  result.total
    integer    **参数解释**：
    总数。
    **取值范围**：
    不涉及。
  result.repositories.[N].id
    string    **参数解释**：
    ID。
    **取值范围**：
    不涉及。
  result.repositories.[N].status
    string    **参数解释**：
    仓库状态。
    **取值范围**：
    - active：正常。
    - delete：删除。
    - disabled：无效。
    - view：可浏览。
    - trash：废弃。
  result.repositories.[N].domainId
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  result.repositories.[N].region
    string    **参数解释**：
    区域。
    **取值范围**：
    不涉及。
  result.repositories.[N].createdTime
    string    **参数解释**：
    创建时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.repositories.[N].modifiedTime
    string    **参数解释**：
    修改时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.repositories.[N].createdUserId
    string    **参数解释**：
    创建人ID。
    **取值范围**：
    不涉及。
  result.repositories.[N].createdUserName
    string    **参数解释**：
    创建人名称。
    **取值范围**：
    不涉及。
  result.repositories.[N].modifiedUserId
    string    **参数解释**：
    修改人ID。
    **取值范围**：
    不涉及。
  result.repositories.[N].modifiedUserName
    string    **参数解释**：
    修改人名称。
    **取值范围**：
    不涉及。
  result.repositories.[N].name
    string    **参数解释**：
    仓库ID。
    **取值范围**：
    不涉及。
  result.repositories.[N].disable
    boolean    **参数解释**：
    是否禁用。
    **取值范围**：
    不涉及。
  result.repositories.[N].format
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
  result.repositories.[N].repoType
    string    **参数解释**：
    仓库类型。
    **取值范围**：
    - hosted：本地仓库。
    - remote：代理仓库。
    - virtual：虚拟仓库。
  result.repositories.[N].policy
    string    **参数解释**：
    仓库策略。
    **取值范围**：
    - release：正式仓库。
    - snapshot：快照仓库。
  result.repositories.[N].tabId
    string    **参数解释**：
    用于标记一对Maven仓库(release、snapshot)，相同的tab_id即为一对Maven仓库。
    **取值范围**：
    不涉及。
  result.repositories.[N].repositoryName
    string    **参数解释**：
    仓库名称。
    **取值范围**：
    不涉及。
  result.repositories.[N].displayName
    string    **参数解释**：
    展示的仓库名称。
    **取值范围**：
    不涉及。
  result.repositories.[N].description
    string    **参数解释**：
    仓库描述。
    **取值范围**：
    不涉及。
  result.repositories.[N].projectId
    string    **参数解释**：
    项目id。
    **取值范围**：
    不涉及。
  result.repositories.[N].includesPattern
    string    **参数解释**：
    路径包含规则。
    **取值范围**：
    不涉及。
  result.repositories.[N].deploymentPolicy
    string    **参数解释**：
    覆盖策略。
    **取值范围**：
    不涉及。
  result.repositories.[N].shareRight
    string    **参数解释**：
    共享权限级别。
    **取值范围**：
    PROJECT
  result.repositories.[N].url
    string    **参数解释**：
    仓库地址。
    **取值范围**：
    不涉及。
  result.repositories.[N].packageType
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
  result.repositories.[N].storageSummaryInfo.filesCount
    integer    **参数解释**：
    文件总数。
     **取值范围**：
    不涉及。
  result.repositories.[N].storageSummaryInfo.usedSpace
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
    "repositories": [
      {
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
      }
    ],
    "total": 0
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
