# ListProjectSecretsTags

查询用户在指定项目下的所有凭据标签集合。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/csms/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CSMS ListProjectSecretsTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。
  tags.[N].values.[N]
    array<string>    标签值集合
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "val1"
      ]
    },
    {
      "key": "key2",
      "values": [
        "val2"
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 502）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 504）

```json
{
  "error": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
