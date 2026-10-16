# ListCategory

获取作业目录。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/quality/categories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --limit
    optional    integer    query    分页时每页的条数,最大值为100
  --offset
    optional    integer    query    分页偏移量
```

## 请求示例

```bash
hcloud DataArtsStudio ListCategory --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    目录ID，根目录的ID为0
  [N].name
    string    名称
  [N].type
    string    类型 built_in:系统内置 user-defined: 用户自定义
  [N].pid
    string    父目录ID
  [N].sub_categories.[N].id
    integer    目录ID，根目录的ID为0
  [N].sub_categories.[N].name
    string    名称
  [N].sub_categories.[N].type
    string    类型 built_in:系统内置 user-defined: 用户自定义
  [N].sub_categories.[N].pid
    string    父目录ID
  [N].sub_categories.[N].sub_categories
    object    子目录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": 0,
    "name": "全部",
    "pid": "-1",
    "sub_categories": [
      {
        "id": 1012384968858652700,
        "name": "qwe",
        "pid": "0",
        "sub_categories": [],
        "type": "user-defined"
      }
    ],
    "type": "built_in"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
