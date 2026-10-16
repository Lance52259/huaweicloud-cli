# GetProjectConfigs

查询租户特性配置信息

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/project/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --feature
    optional    string    query    特性key。
```

## 请求示例

```bash
hcloud CPH GetProjectConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  configs.[N].project_id
    string    项目ID。
  configs.[N].feature
    string    特性key。
  configs.[N].switch
    boolean    特性开关。
  configs.[N].description
    string    特性描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": [
    "string"
  ],
  "request_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
