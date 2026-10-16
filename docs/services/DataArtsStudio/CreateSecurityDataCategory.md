# CreateSecurityDataCategory

创建数据分类。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/data-category`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --category_name
    required    string    body    数据分类名称。
  --description
    optional    string    body    数据分类描述。
  --parent_id
    optional    string    body    父数据分类id，通过调用查询数据分类列表接口获取，最外层数据分类的父数据分类id为-1。默认为-1
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateSecurityDataCategory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateSecurityDataCategory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category_name": "value",
    "description": "value",
    "parent_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateSecurityDataCategory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  category_id
    string    数据分类id。
  category_name
    string    数据分类名称。
  description
    string    数据分类描述。
  category_level
    integer    数据分类层级。
  root_id
    string    分类树根节点。
  parent_id
    string    父分类节点。
  category_path
    string    分类树路径。
  create_by
    string    创建者。
  create_time
    integer    创建时间。
  update_by
    string    更新者。
  update_time
    integer    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category_id": "test_id",
  "category_level": 0,
  "category_name": "category_1",
  "category_path": "category_1",
  "create_by": "test_user_name",
  "create_time": 1716605035984,
  "description": "",
  "parent_id": -1,
  "root_id": "test_id",
  "update_by": null,
  "update_time": null
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
