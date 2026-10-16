# ShowBuildParamsList

编辑页获取参数类型的接口

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/build-params`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowBuildParamsList --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    object    错误
  result.build_parameters.[N].name
    string    参数名
  result.build_parameters.[N].title
    string    名称
  result.build_parameters.[N].params.[N].name
    string    参数名
  result.build_parameters.[N].params.[N].title
    string    名称
  result.build_parameters.[N].params.[N].type
    string    类型
  result.build_parameters.[N].params.[N].required
    boolean    必填
  result.build_parameters.[N].params.[N].constraints.[N].errormsg
    string    错误信息
  result.build_parameters.[N].params.[N].constraints.[N].type
    string    类型
  result.build_parameters.[N].params.[N].constraints.[N].value
    string    参考值
  result.build_parameters.[N].params.[N].deletion
    boolean    删除
  result.build_parameters.[N].params.[N].defaults
    boolean    默认
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "build_parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "constraints": [
              {
                "errormsg": "Enter a maximum of 128 characters.",
                "language": null,
                "region": null,
                "type": "maxLen",
                "value": "128"
              },
              {
                "errormsg": "Enter at least 1 character.",
                "language": null,
                "region": null,
                "type": "minLen",
                "value": "1"
              },
              {
                "errormsg": "Enter 1 to 128 characters. Only letters (not case-sensitive), digits, and underscores (_) are allowed.",
                "language": null,
                "region": null,
                "type": "regex",
                "value": "^[a-z0-9A-Z\\_]{1,128}$"
              }
            ],
            "defaults": false,
            "deletion": false,
            "name": "name",
            "required": true,
            "title": "Parameter",
            "type": "text"
          }
        ],
        "title": "String Parameters"
      }
    ]
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
