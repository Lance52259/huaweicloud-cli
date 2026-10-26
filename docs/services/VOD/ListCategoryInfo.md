# ListCategoryInfo

## 典型场景 ##
  查询指定分类信息，及其子分类（即下一级分类）的列表。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/asset/categories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --id
    required    array<integer>    query    视频分类ID，最多支持10个，传0表示查询所有一级分类
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VOD ListCategoryInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListCategoryInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD ListCategoryInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
