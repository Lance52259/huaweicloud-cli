# ShowRepositoryNavigationOutline

获取代码导航大纲

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/nav/outline`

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

1. 执行 `hcloud CodeArtsRepo ShowRepositoryNavigationOutline/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowRepositoryNavigationOutline/v4 --skeleton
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
    "ref": "value",
    "revision": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ShowRepositoryNavigationOutline/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_path": "Test.java",
  "message": "",
  "result": "0",
  "revision": "23af980a11c164fxxxx3c9e4b8e3f25ba5c9c3aa",
  "symbols": [
    {
      "children": [
        {
          "children": null,
          "def": {
            "blob": "69db78cd4b81exxx838149771852e7f7da71",
            "extend": "",
            "file_path": "Test.java",
            "line_image": "public static String toJson(Object object) ",
            "line_number": 34,
            "range": "33-41",
            "revision": "23af980a11cxxxd3c9e4b8e3f25ba5c9c3aa",
            "syntax_type": "method",
            "tag_name": "toJson"
          }
        },
        {
          "children": null,
          "def": {
            "blob": "69db78cd4b81eb82xxx771852e7f7da71",
            "extend": "",
            "file_path": "Test.java",
            "line_image": "public static \u003cT\u003e T fromJson(String json,   lass\u003cT\u003e clazz)                 {",
            "line_number": 51,
            "range": "50-58",
            "revision": "23af980a11c164f9c1d3c9e4b8e3f25ba5c9c3aa",
            "syntax_type": "method",
            "tag_name": "fromJson"
          }
        },
        {
          "children": null,
          "def": {
            "blob": "69db78cd4b81xxx38149771852e7f7da71",
            "extend": "",
            "file_path": "Test.java",
            "line_image": "public static \u003cT\u003e List\u003cT\u003e fromJsonToList(String json,   lass\u003cT\u003e clazz) {",
            "line_number": 68,
            "range": "67-81",
            "revision": "23af980a11c164f9c1d3c9e4b8e3f25ba5c9c3aa",
            "syntax_type": "method",
            "tag_name": "fromJsonToList"
          }
        }
      ],
      "def": {
        "blob": "69db78cd4b81xxx214838149771852e7f7da71",
        "extend": "",
        "file_path": "Test.java",
        "line_image": "public class JacksonUtils {",
        "line_number": 25,
        "range": "23-82",
        "revision": "23af980a11c164f9c1d3c9e4b8e3f25ba5c9c3aa",
        "syntax_type": "class",
        "tag_name": "JacksonUtils"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
