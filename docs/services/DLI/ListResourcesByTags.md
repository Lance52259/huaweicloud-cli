# ListResourcesByTags

查询资源实例列表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/{{resource_type}}/resource-instances/filter`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    资源类型
  --limit
    optional    integer    query    查询记录数
  --offset
    optional    integer    query    索引位置偏移量
  --matches.[N].key
    optional    string    body    键
  --matches.[N].value
    optional    string    body    值
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].values.[N]
    optional    array<string>    body    Values
  --without_any_tag
    optional    boolean    body    是否不包含任意一个标签
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListResourcesByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListResourcesByTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListResourcesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_detail
    object    资源详情。
  resources.[N].resource_id
    string    资源id。
  resources.[N].resource_name
    string    资源名称。
  resources.[N].tags
    object    标签列表。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "17c618c7-0c10-404b-88a7-75d777bcc3d9",
      "resource_name": "sql_ylb0530",
      "tags": null
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
