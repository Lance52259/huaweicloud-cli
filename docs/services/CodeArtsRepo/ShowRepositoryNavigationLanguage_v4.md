# ShowRepositoryNavigationLanguage

获取代码导航功能的语言信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/nav/language`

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
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryNavigationLanguage/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "language_list": [
    {
      "extension_list": [
        ".c",
        ".h"
      ],
      "name": "c"
    },
    {
      "extension_list": [
        ".cpp",
        ".hpp",
        ".C",
        ".hxx",
        ".cc",
        ".cxx"
      ],
      "name": "cpp"
    },
    {
      "extension_list": [
        ".go"
      ],
      "name": "go"
    },
    {
      "extension_list": [
        ".java"
      ],
      "name": "java"
    },
    {
      "extension_list": [
        ".js"
      ],
      "name": "javascript"
    },
    {
      "extension_list": [
        ".rs"
      ],
      "name": "rust"
    },
    {
      "extension_list": [
        ".rb"
      ],
      "name": "ruby"
    },
    {
      "extension_list": [
        ".php"
      ],
      "name": "php"
    },
    {
      "extension_list": [
        ".py"
      ],
      "name": "python"
    },
    {
      "extension_list": [
        ".cs"
      ],
      "name": "csharp"
    },
    {
      "extension_list": [
        ".scala"
      ],
      "name": "scala"
    },
    {
      "extension_list": [
        ".ts"
      ],
      "name": "typescript"
    },
    {
      "extension_list": [
        ".cangjie",
        ".cj"
      ],
      "name": "cangjie"
    }
  ],
  "message": "",
  "result": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
