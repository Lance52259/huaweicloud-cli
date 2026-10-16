# ListMergeRequestConflictFiles

获取所有的冲突文件

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/conflict-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_iid
    required    integer    path    **参数解释：**
     合并请求 iid。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hide_content
    optional    boolean    query    **参数解释：**
    如为true,隐藏文件冲突详情
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "hide_content": true,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  blob_icon
    string    blob_icon
  blob_path
    string    blob 路径
  conflict_type
    string    冲突类型
  content
    string    内容
  content_path
    string    内容路径
  error_message
    string    错误信息
  new_path
    string    **参数解释：**
    新文件名称。
  old_path
    string    **参数解释：**
    旧文件名称。
  sections
    array    片段
  sections.conflict
    boolean    是否冲突
  sections.id
    string    编号
  sections.lines
    array    冲突行列表
  sections.lines.can_receive_suggestion
    boolean    可接受建议
  sections.lines.line_code
    string    行
  sections.lines.meta_data
    string    -
  sections.lines.meta_data.new_pos
    integer    新列位置
  sections.lines.meta_data.old_pos
    integer    旧列位置
  sections.lines.new_line
    integer    新行
  sections.lines.old_line
    integer    旧行
  sections.lines.rich_text
    string    富文本
  sections.lines.text
    string    文本
  sections.lines.type
    string    类型
  type
    string    类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "blob_icon": "string",
    "blob_path": "string",
    "conflict_type": "string",
    "content": "string",
    "content_path": "string",
    "error_message": "string",
    "new_path": "string",
    "old_path": "string",
    "sections": [
      {
        "conflict": true,
        "id": "string",
        "lines": [
          {
            "can_receive_suggestion": true,
            "line_code": "string",
            "meta_data": {
              "new_pos": 0,
              "old_pos": 0
            },
            "new_line": 0,
            "old_line": 0,
            "rich_text": "string",
            "text": "string",
            "type": "string"
          }
        ]
      }
    ],
    "type": "string"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
