# ListFiles

当项目或文件数量庞大时，分页查询项目或文件列表。可根据文件名、文件状态和文件的发布状态等参数进行过滤，从而快速找到所需文件，包含文件名、文件大小和下载地址等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`POST /devreposerver/v5/files/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --category
    optional    string    body    **参数解释**:
    发布包状态。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --extension
    optional    string    body    **参数解释**:
    后缀名。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --order_by
    optional    string    body    **参数解释**:
    排序字段。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --page_no
    optional    integer    body    **参数解释**:
    页码。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值1。
    **默认取值**:
    1
  --page_size
    optional    integer    body    **参数解释**:
    每页大小。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值1，最大值100。
    **默认取值**:
    10
  --parent_id
    optional    string    body    **参数解释**:
    父级目录id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --project_id
    optional    string    body    **参数解释**:
    项目id，对应"需求管理 CodeArts Req"项目唯一标识，私有依赖库首页地址栏url https://{host}/cloudartifact/project/{project_id}/repository中project_id变量的值。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能使用小写英文字符及数字，字符串长度为32位。
    **默认取值**:
    不涉及。
  --search_name
    optional    string    body    **参数解释**:
    搜索关键字。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --search_type
    optional    string    body    **参数解释**:
    搜索类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sort
    optional    string    body    **参数解释**:
    排序方式。
    **约束限制**:
    不涉及。
    **取值范围**:
    升序或降序。
    **默认取值**:
    不涉及。
  --status
    optional    string    body    **参数解释**:
    文件状态。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ListFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ListFiles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category": "value",
    "extension": "value",
    "order_by": "value",
    "page_no": 1,
    "page_size": 1,
    "parent_id": "value",
    "project_id": "value",
    "search_name": "value",
    "search_type": "value",
    "sort": "value",
    "status": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListFiles --cli-profile=profileName --cli-jsonInput=request.json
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
  result.total_records
    integer    **参数解释**:
    总记录数。
    **取值范围**:
    不涉及。
  result.total_pages
    integer    **参数解释**:
    总页数。
    **取值范围**:
    不涉及。
  result.data.[N].id
    string    **参数解释**:
    id。
    **取值范围**:
    不涉及。
  result.data.[N].file_id
    string    **参数解释**:
    文件id。
    **取值范围**:
    不涉及。
  result.data.[N].repo_name
    string    **参数解释**:
    仓库id。
    **取值范围**:
    不涉及。
  result.data.[N].project_name
    string    **参数解释**:
    项目名称。
    **取值范围**:
    不涉及。
  result.data.[N].parent_id
    string    **参数解释**:
    父级目录ID。
    **取值范围**:
    不涉及。
  result.data.[N].name
    string    **参数解释**:
    文件名。
    **取值范围**:
    不涉及。
  result.data.[N].file_name
    string    **参数解释**:
    文件名。
    **取值范围**:
    不涉及。
  result.data.[N].type
    string    **参数解释**:
    文件类型, folder代表是目录,file代表文件。
    **取值范围**:
    不涉及。
  result.data.[N].category
    string    **参数解释**:
    发布包状态 test为测试包 prod为发布包。
    **取值范围**:
    不涉及。
  result.data.[N].extension
    string    **参数解释**:
    文件扩展名。
    **取值范围**:
    不涉及。
  result.data.[N].path
    string    **参数解释**:
    文件路径。
    **取值范围**:
    不涉及。
  result.data.[N].full_path
    string    **参数解释**:
    文件路径(含项目)。
    **取值范围**:
    不涉及。
  result.data.[N].size
    integer    **参数解释**:
    文件大小,单位为byte。
    **取值范围**:
    不涉及。
  result.data.[N].md5
    string    **参数解释**:
    md5校验和。
    **取值范围**:
    不涉及。
  result.data.[N].sha256
    string    **参数解释**:
    sha256校验和。
    **取值范围**:
    不涉及。
  result.data.[N].download_url
    string    **参数解释**:
    下载地址。
    **取值范围**:
    不涉及。
  result.data.[N].download_url_with_id
    string    **参数解释**:
    带有id的下载地址。
    **取值范围**:
    不涉及。
  result.data.[N].web_url
    string    **参数解释**:
    历史版本遗留字段，请忽略。
    **取值范围**:
    不涉及。
  result.data.[N].version_enable
    boolean    **参数解释**:
    判断当前文件或文件夹父目录是否为版本路径，即仓库下第一层子目录。
    **取值范围**:
    - true：父目录是版本路径。
    - false：父目录不是版本路径。
  result.data.[N].migrated_state
    integer    **参数解释**:
    migrated_state。
    **取值范围**:
    该参数为内部数据改造参数，无业务含义，请忽略。
  result.data.[N].upload_id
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
    "data": [
      {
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
      }
    ],
    "total_pages": 0,
    "total_records": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
