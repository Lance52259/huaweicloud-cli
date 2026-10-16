# ListCategoryInfo

## 典型场景 ##
  查询指定分类信息，及其子分类（即下一级分类）的列表。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/asset/categories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --id
    required    array<integer>    query    视频分类ID，最多支持10个，传0表示查询所有一级分类
```

## 请求示例

1. 执行 `hcloud VOD ListCategoryInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListCategoryInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": [
      "value1"
    ]
  }
}
```

```bash
hcloud VOD ListCategoryInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    查询的分类ID，-1表示默认的其他分类
  [N].name
    string    查询的分类名称
  [N].sub_categories.[N].id
    integer    查询的分类ID
  [N].sub_categories.[N].name
    string    查询的分类名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": 0,
    "name": "string",
    "sub_categories": [
      {
        "id": 0,
        "name": "string"
      }
    ]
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
