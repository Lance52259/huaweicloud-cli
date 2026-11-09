# ListMergeRequestConflictFiles

获取所有的冲突文件

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/conflict-files`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].old_path
    string    **参数解释：**
    旧文件名称。
  [N].new_path
    string    **参数解释：**
    新文件名称。
  [N].blob_icon
    string    blob_icon
  [N].blob_path
    string    blob 路径
  [N].conflict_type
    string    冲突类型
  [N].content
    string    内容
  [N].content_path
    string    内容路径
  [N].sections.[N].conflict
    boolean    是否冲突
  [N].sections.[N].lines.[N].line_code
    string    行
  [N].sections.[N].lines.[N].type
    string    类型
  [N].sections.[N].lines.[N].old_line
    integer    旧行
  [N].sections.[N].lines.[N].new_line
    integer    新行
  [N].sections.[N].lines.[N].text
    string    文本
  [N].sections.[N].lines.[N].meta_data.old_pos
    integer    旧列位置
  [N].sections.[N].lines.[N].meta_data.new_pos
    integer    新列位置
  [N].sections.[N].lines.[N].rich_text
    string    富文本
  [N].sections.[N].lines.[N].can_receive_suggestion
    boolean    可接受建议
  [N].sections.[N].id
    string    编号
  [N].type
    string    类型
  [N].error_message
    string    错误信息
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
