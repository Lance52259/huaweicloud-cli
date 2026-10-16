# ListRepositoryNavigationReferences

获取代码导航引用关系

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/nav/references`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
