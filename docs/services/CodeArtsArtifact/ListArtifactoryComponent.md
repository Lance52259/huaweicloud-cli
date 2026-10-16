# ListArtifactoryComponent

查询仓库文件详情

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/{{repo_name}}/file-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --repo_name
    required    string    path    仓库名称
  --tenant_id
    required    string    path    租户id
  --format
    required    string    query    仓库格式
  --path
    required    string    query    仓库中路径
  --instance_id
    optional    string    query    实例id
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ListArtifactoryComponent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ListArtifactoryComponent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "repo_name": "value",
    "tenant_id": "value"
  },
  "query": {
    "format": "value",
    "instance_id": "value",
    "path": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListArtifactoryComponent --cli-profile=profileName --cli-jsonInput=request.json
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
  result.repo
    string    **参数解释**: 
    仓库id。
    **取值范围**:
    不涉及。
  result.path
    string    **参数解释**: 
    文件路径。
    **取值范围**:
    不涉及。
  result.name
    string    **参数解释**: 
    文件名。
    **取值范围**:
    不涉及。
  result.created
    string    **参数解释**: 
    创建时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**:
    不涉及。
  result.createdBy
    string    **参数解释**: 
    创建人。
    **取值范围**:
    不涉及。
  result.lastModified
    string    **参数解释**: 
    最后修改时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**:
    不涉及。
  result.lastUpdated
    string    **参数解释**: 
    最后修改时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**:
    不涉及。
  result.modifiedBy
    string    **参数解释**: 
    修改人。
    **取值范围**:
    不涉及。
  result.uri
    string    **参数解释**: 
    访问地址。
    **取值范围**:
    不涉及。
  result.downloadUri
    string    **参数解释**: 
    下载地址。
    **取值范围**:
    不涉及。
  result.size
    string    **参数解释**: 
    文件大小。
    **取值范围**:
    不涉及。
  result.attention
    string    **参数解释**: 
    是否关注。
    **取值范围**:
    1，表示已关注。
    0，表示未关注。
  result.checksums.sha512
    string    **参数解释**: 
    sha512校验和。
    **取值范围**:
    不涉及。
  result.checksums.sha256
    string    **参数解释**: 
    sha256校验和。
    **取值范围**:
    不涉及。
  result.checksums.sha1
    string    **参数解释**: 
    sha1校验和。
    **取值范围**:
    不涉及。
  result.checksums.md5
    string    **参数解释**: 
    md5校验和。
    **取值范围**:
    不涉及。
  result.downloadInfo.uri
    string    **参数解释**: 
    文件地址。
    **取值范围**:
    不涉及。
  result.downloadInfo.downloadCount
    integer    **参数解释**: 
    下载次数。
    **取值范围**:
    不涉及。
  result.downloadInfo.lastDownloaded
    integer    **参数解释**: 
    最后一次下载时间。
    **取值范围**:
    不涉及。
  result.downloadInfo.remoteDownloadCount
    integer    **参数解释**: 
    被远程下载次数。
    **取值范围**:
    不涉及。
  result.downloadInfo.remoteLastDownloaded
    integer    **参数解释**: 
    被远程下载时间。
    **取值范围**:
    不涉及。
  result.downloadInfo.lastDownloadedBy
    string    **参数解释**: 
    最后下载人。
    **取值范围**:
    不涉及。
  result.gavDisplay.gavInfo
    string    **参数解释**: 
    坐标信息。
    **取值范围**:
    不涉及。
  result.gavDisplay.configInfo
    string    **参数解释**: 
    配置信息。
    **取值范围**:
    不涉及。
  result.originalChecksums
    object    **参数解释**: 
    校验和。
    **取值范围**:
    不涉及。
  result.displayName
    string    **参数解释**: 
    展示的名称。
    **取值范围**:
    不涉及。
  result.display_size
    string    **参数解释**: 
    展示的大小。
    **取值范围**:
    不涉及。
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
