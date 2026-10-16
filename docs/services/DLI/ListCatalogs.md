# ListCatalogs

该API获取指定项目下所有catalog信息

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/catalogs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页的单页数量。
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud DLI ListCatalogs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  catalogs
    array    项目下所有catalog信息
  catalogs.create_time
    integer    创建时间
  catalogs.description
    string    描述
  catalogs.name
    string    DLI侧catalog映射名称。
  catalogs.parameters
    object    属性中包含type和externalCatalog
  catalogs.parameters.{*}
    string    -
  catalogs.status
    string    catalog状态。CREATING：catalog创建中；ACTIVE：catalog可使用；FAILED：catalog创建失败。
  is_success
    boolean    是否成功
  total_count
    integer    catalog总数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalogs": [
    {
      "create_time": 0,
      "description": "string",
      "name": "string",
      "parameters": {
        "{*}": "string"
      },
      "status": "string"
    }
  ],
  "is_success": true,
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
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
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
