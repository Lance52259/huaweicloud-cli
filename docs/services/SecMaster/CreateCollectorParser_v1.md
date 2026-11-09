# CreateCollectorParser

创建采集解析器

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --title
    required    string    body    相关标题
  --description
    optional    string    body    描述信息
  --modules.[N].connection_module_id
    optional    string    body    UUID
  --modules.[N].fields.[N].connection_module_id
    optional    string    body    UUID
  --modules.[N].fields.[N].name
    optional    string    body    名称
  --modules.[N].fields.[N].other
    optional    string    body    其他信息
  --modules.[N].fields.[N].template_field_id
    optional    string    body    UUID
  --modules.[N].fields.[N].type
    optional    string    body    类型
  --modules.[N].fields.[N].value
    optional    string    body    值
  --modules.[N].name
    optional    string    body    名称
  --modules.[N].template_id
    optional    string    body    UUID
  --parser_id
    optional    string    body    UUID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateCollectorParser/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateCollectorParser/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description",
    "modules": [
      {
        "connection_module_id": "00000000-0000-0000-0000-000000000000",
        "fields": [
          {
            "connection_module_id": "00000000-0000-0000-0000-000000000000",
            "name": "string",
            "other": "string",
            "template_field_id": "00000000-0000-0000-0000-000000000000",
            "type": "string",
            "value": "string"
          }
        ],
        "name": "string",
        "template_id": "00000000-0000-0000-0000-000000000000"
      }
    ],
    "parser_id": "00000000-0000-0000-0000-000000000000",
    "title": "Test Title"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateCollectorParser/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  parser_id
    string    UUID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "parser_id": "adca0d1b-9b4a-4543-9918-026455cf8825"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
