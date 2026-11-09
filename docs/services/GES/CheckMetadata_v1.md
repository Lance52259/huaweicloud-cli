# CheckMetadata

校验用户选择的数据集和元数据文件。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/graphs/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action_id
    required    string    query    图actionId
  --edgesetPath
    required    string    body    边数据集的OBS路径。
  --schemaPath
    required    string    body    元数据文件的OBS路径。
  --edgesetFormat
    optional    string    body    边数据集格式。当前仅支持csv。
    
    默认为csv。
  --vertexsetFormat
    optional    string    body    点数据集格式。当前仅支持csv。
    
    默认为csv。
  --vertexsetPath
    optional    string    body    点数据集OBS路径。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GES CheckMetadata/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES CheckMetadata/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "edgesetFormat": "csv",
    "edgesetPath": "ges-graphs/demo_movie/edge.csv",
    "schemaPath": "ges-graphs/demo_movie/schema.xml",
    "vertexsetFormat": "csv",
    "vertexsetPath": "ges-graphs/demo_movie/vertex.csv"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GES CheckMetadata/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "GES.7017",
  "errorMessage": "The object does not exist. Check whether the bucket or object name is correct."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
