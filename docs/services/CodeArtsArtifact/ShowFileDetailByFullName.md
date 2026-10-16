# ShowFileDetailByFullName

在日常数据管理工作中，根据文件完整路径查询指定文件详情，包含文件名、文件大小、下载地址、校验和、文件状态和发布状态等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /devreposerver/v5/files/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --file_name
    required    string    query    **参数解释**：
    文件名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowFileDetailByFullName --cli-profile=profileName --file_name=value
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
    string    **参数解释**:
    id。
    **取值范围**:
    不涉及。
  result.file_id
    string    **参数解释**:
    文件id。
    **取值范围**:
    不涉及。
  result.repo_name
    string    **参数解释**:
    仓库id。
    **取值范围**:
    不涉及。
  result.project_name
    string    **参数解释**:
    项目名称。
    **取值范围**:
    不涉及。
  result.parent_id
    string    **参数解释**:
    父级目录ID。
    **取值范围**:
    不涉及。
  result.name
    string    **参数解释**:
    文件名。
    **取值范围**:
    不涉及。
  result.file_name
    string    **参数解释**:
    文件名。
    **取值范围**:
    不涉及。
  result.type
    string    **参数解释**:
    文件类型, folder代表是目录,file代表文件。
    **取值范围**:
    不涉及。
  result.category
    string    **参数解释**:
    发布包状态 test为测试包 prod为发布包。
    **取值范围**:
    不涉及。
  result.extension
    string    **参数解释**:
    文件扩展名。
    **取值范围**:
    不涉及。
  result.path
    string    **参数解释**:
    文件路径。
    **取值范围**:
    不涉及。
  result.full_path
    string    **参数解释**:
    文件路径(含项目)。
    **取值范围**:
    不涉及。
  result.size
    integer    **参数解释**:
    文件大小,单位为byte。
    **取值范围**:
    不涉及。
  result.md5
    string    **参数解释**:
    md5校验和。
    **取值范围**:
    不涉及。
  result.sha256
    string    **参数解释**:
    sha256校验和。
    **取值范围**:
    不涉及。
  result.download_url
    string    **参数解释**:
    下载地址。
    **取值范围**:
    不涉及。
  result.download_url_with_id
    string    **参数解释**:
    带有id的下载地址。
    **取值范围**:
    不涉及。
  result.web_url
    string    **参数解释**:
    历史版本遗留字段，请忽略。
    **取值范围**:
    不涉及。
  result.version_enable
    boolean    **参数解释**:
    判断当前文件或文件夹父目录是否为版本路径，即仓库下第一层子目录。
    **取值范围**:
    - true：父目录是版本路径。
    - false：父目录不是版本路径。
  result.migrated_state
    integer    **参数解释**:
    migrated_state。
    **取值范围**:
    该参数为内部数据改造参数，无业务含义，请忽略。
  result.upload_id
    string    **参数解释**:
    该参数无返回值，请忽略。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "category": "string",
    "download_url": "string",
    "download_url_with_id": "string",
    "extension": "string",
    "file_id": "string",
    "file_name": "string",
    "full_path": "string",
    "id": "string",
    "md5": "string",
    "migrated_state": 0,
    "name": "string",
    "parent_id": "string",
    "path": "string",
    "project_name": "string",
    "repo_name": "string",
    "sha256": "string",
    "size": 0,
    "type": "string",
    "upload_id": "string",
    "version_enable": true,
    "web_url": "string"
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
