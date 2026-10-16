# ShowCatalog

该API用于描述DLI catalog详情

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/catalogs/{{catalog_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名称。
```

## 请求示例

```bash
hcloud DLI ShowCatalog --cli-profile=profileName --project_id=value --catalog_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    创建时间
  description
    string    描述
  is_success
    boolean    是否成功。
  name
    string    DLI侧catalog映射名称。
  parameters
    object    -
  parameters.{*}
    string    -
  status
    string    catalog状态。CREATING：catalog创建中；ACTIVE：catalog可使用；FAILED：catalog创建失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "description": "string",
  "is_success": true,
  "name": "string",
  "parameters": {
    "{*}": "string"
  },
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Exception thrown in awaitResult: "
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
