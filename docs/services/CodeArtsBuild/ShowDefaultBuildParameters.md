# ShowDefaultBuildParameters

获取编译构建默认参数

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/default-parameters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowDefaultBuildParameters --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].name
    string    参数定义
  result.[N].params.[N].name
    string    参数元数据
  result.[N].params.[N].value
    string    值
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "name": "hudson.model.StringParameterDefinition",
      "params": [
        {
          "name": "name",
          "value": "codeBranch"
        },
        {
          "name": "type",
          "value": "normalparam"
        },
        {
          "name": "defaultValue",
          "value": "master"
        },
        {
          "name": "description",
          "value": "Code branch, predefined parameters"
        },
        {
          "name": "deletion",
          "value": "false"
        },
        {
          "name": "defaults",
          "value": "true"
        }
      ]
    }
  ],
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
