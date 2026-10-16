# CreateCollectorParser

创建采集解析器

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SecMaster CreateCollectorParser/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateCollectorParser/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "modules": [
      {
        "connection_module_id": "value",
        "fields": [
          {
            "connection_module_id": "value",
            "name": "value",
            "other": "value",
            "template_field_id": "value",
            "type": "value",
            "value": "value"
          }
        ],
        "name": "value",
        "template_id": "value"
      }
    ],
    "parser_id": "value",
    "title": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateCollectorParser/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
