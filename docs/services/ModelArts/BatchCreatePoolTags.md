# BatchCreatePoolTags

批量创建资源池标签接口用于为指定资源池添加或更新多个标签信息。该接口适用于以下场景：当需要对资源池进行统一分类管理（如成本归属、环境标识）、批量配置元数据（如项目归属、负责人信息）或更新已有标签值时，管理员可通过此接口一次性操作多个标签。使用该接口的前提条件是目标资源池必须已存在且处于可管理状态，调用者需具备资源池标签管理权限，且提交的标签数据需符合格式规范（如key非空、value长度限制）。操作完成后，系统将为资源池添加新标签或覆盖同名标签的值，且不会影响资源池的其他配置属性。若资源池不存在、用户权限不足、标签格式错误或系统服务异常，接口将返回对应的错误信息（如"404 Not Found"、"403 Forbidden"、"400 Bad Request"或"503 Service Unavailable"）。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/pools/{{pool_name}}/tags/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：资源池名称。取自资源池详情的metadata字段中的name的值。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tags.[N].key
    required    string    body    **参数解释**：标签的key。
    **取值范围**：不涉及。
  --tags.[N].value
    required    string    body    **参数解释**：标签的value。
    **取值范围**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts BatchCreatePoolTags --cli-profile=profileName --project_id=value --pool_name=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  tags.[N].key
    string    **参数解释**： 资源类型的标签。
    **取值范围**： 不涉及。
  tags.[N].values.[N]
    array<string>    **参数解释**： 资源类型的标签值。
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "tags": [
    {
      "key": "test",
      "value": "service-gpu"
    },
    {
      "key": "model_version",
      "value": "0.1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
