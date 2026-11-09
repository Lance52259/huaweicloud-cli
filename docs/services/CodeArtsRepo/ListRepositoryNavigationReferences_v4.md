# ListRepositoryNavigationReferences

获取代码导航引用关系

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/nav/references`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --blob
    required    string    query    **参数解释：**
    blob文件ID。通过[[查询某个仓库的文件信息](https://support.huaweicloud.com/api-codeartsrepo/ListFilesByQuery.html)](tag:hws)[[查询某个仓库的文件信息](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListFilesByQuery.html)](tag:hws_hk)[查询某个仓库的文件信息](tag:hcs,hcs_sm)接口查询某个仓库的文件信息获取。
    **取值范围：**
    不涉及。
  --file_path
    required    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  --language
    required    string    query    **参数解释：**
    代码语言
    **取值范围：**
    - C
    - C++
    - Go
    - Java
    - JavaScript
    - PHP
    - Python
    - Ruby
    - Rust
  --symbol
    required    string    query    **参数解释：**
    搜索符号（页面选中的字符串）
    **取值范围：**
    不涉及
  --path
    optional    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过100000。
  --ref
    optional    string    query    **参数解释：**
    引用，可以是分支名称、标签名称或者commitid，如果不传则为默认分支。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --revision
    optional    string    query    **参数解释：**
    版本提交id
    **取值范围：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "blob": "value",
    "file_path": "value",
    "language": "value",
    "path": "value",
    "ref": "value",
    "revision": "value",
    "symbol": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    **参数解释：**
    结果标识。
    **约束限制：**
    不涉及。
  message
    string    **参数解释：**
    结果消息。
    **约束限制：**
    不涉及。
  defs.[N].tag_name
    string    **参数解释：**
    标记名称。
    **约束限制：**
    不涉及。
  defs.[N].file_path
    string    **参数解释：**
    文件路径。
    **约束限制：**
    不涉及。
  defs.[N].blob
    string    **参数解释：**
    blob文件ID。
    **约束限制：**
    不涉及。
  defs.[N].line_image
    string    **参数解释：**
    索引行简要内容。
    **约束限制：**
    不涉及。
  defs.[N].line_number
    integer    **参数解释：**
    行号。
    **约束限制：**
    不涉及。
  defs.[N].range
    string    **参数解释：**
    范围信息。
    **约束限制：**
    不涉及。
  defs.[N].syntax_type
    string    **参数解释：**
    语法类型。
    **约束限制：**
    不涉及。
  defs.[N].revision
    string    **参数解释：**
    所在版本号（commit id）。
    **约束限制：**
    不涉及。
  defs.[N].extend
    string    **参数解释：**
    其他信息。
    **约束限制：**
    不涉及。
  refs.[N].tag_name
    string    **参数解释：**
    标记名称。
    **约束限制：**
    不涉及。
  refs.[N].file_path
    string    **参数解释：**
    文件路径。
    **约束限制：**
    不涉及。
  refs.[N].blob
    string    **参数解释：**
    blob文件ID。
    **约束限制：**
    不涉及。
  refs.[N].line_image
    string    **参数解释：**
    索引行简要内容。
    **约束限制：**
    不涉及。
  refs.[N].line_number
    integer    **参数解释：**
    行号。
    **约束限制：**
    不涉及。
  refs.[N].syntax_type
    string    **参数解释：**
    语法类型。
    **约束限制：**
    不涉及。
  refs.[N].revision
    string    **参数解释：**
    所在版本号（commit id）。
    **约束限制：**
    不涉及。
  refs.[N].extend
    string    **参数解释：**
    其他信息。
    **约束限制：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "defs": [],
  "message": "",
  "refs": [
    {
      "blob": "69db78cd4b81ebxxxx38149771852e7f7da71",
      "extend": "",
      "file_path": "Test.java",
      "line_image": "import com.fasterxml.jackson.databind.ObjectMapper;",
      "line_number": 10,
      "revision": "23af980a1xxxxc1d3c9e4b8e3f25ba5c9c3aa",
      "syntax_type": "variable",
      "tag_name": "ObjectMapper"
    },
    {
      "blob": "69db78cd4b81eb82f214838149771852e7f7da71",
      "extend": "",
      "file_path": "Test2.java",
      "line_image": "    private static final ObjectMapper OBJECT_MAPPER = new                 ObjectMapper();",
      "line_number": 26,
      "revision": "23af980a11c1xxxxd3c9e4b8e3f25ba5c9c3aa",
      "syntax_type": "variable",
      "tag_name": "ObjectMapper"
    }
  ],
  "result": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
