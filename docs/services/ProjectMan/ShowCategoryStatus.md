# ShowCategoryStatus

查询工作项状态列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --categories
    required    string    query    **参数解释**：
    工作项类型。
    **约束限制**：
    2~128个字符。
    **取值范围**：
    支持多种工作项类型，使用英文逗号分隔，例如：IR,SR,AR。
    - 系统设备类项目：RR、SF、IR、SR、AR、Task、Bug
    - 独立软件类项目：RR、SF、IR、US、Task、Bug
    - 云服务类项目：RR、Epic、FE、US、Task、Bug
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud ProjectMan ShowCategoryStatus --cli-profile=profileName --project_id=value --categories=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    查询结果总数。 
    **取值范围**：
    不涉及。
  result.status.[N].name
    string    **参数解释**：
    状态名称。
    **取值范围**：
    不涉及
  result.status.[N].belonging
    string    **参数解释**：
    工作项的状态属性。
    **取值范围**：
    START、IN_PROGRESS、END。
  status
    string    **参数解释**：
    状态码。 
    **取值范围**：
    不涉及。
  message
    string    **参数解释**：
    响应信息。 
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": {
    "status": [
      {
        "belonging": "IN_PROGRESS",
        "name": "string"
      }
    ]
  },
  "status": "string",
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
