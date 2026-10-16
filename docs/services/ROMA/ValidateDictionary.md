# ValidateDictionary

校验指定条件的字典是否存在，支持字典名称和字典编码

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/validate-dictionaries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --code
    optional    string    query    待校验是否重复的字典编码，精确匹配
  --name
    optional    string    query    待校验是否重复的字典名称，精确匹配
```

## 请求示例

```bash
hcloud ROMA ValidateDictionary --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    字典名称
    - 字符集：中文、英文字母、数字、下划线和空格
    - 约束：实例下唯一
  code
    string    字典编码
    - 字符集：英文字母、数字、下划线和空格
    - 约束：实例下唯一
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "name": "MyDict"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
