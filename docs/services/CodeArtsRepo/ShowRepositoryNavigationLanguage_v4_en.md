# ShowRepositoryNavigationLanguage

This API is used to obtain the language information of the code navigation function.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/nav/language`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryNavigationLanguage/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    **Definition**
    Result identifier.
    **Constraints**
    N/A
  message
    string    **Definition**
    Result message.
    **Constraints**
    N/A
  language_list.[N].name
    string    **Definition**
    Language name.
    **Constraints**
    N/A
  language_list.[N].extension_list.[N]
    array<string>    **Definition**
    File name extension.
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
