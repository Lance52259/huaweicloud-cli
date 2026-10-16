# CreateTagsByVolulmeIdDT

增加或者更新单个云硬盘的标签。该接口已废弃，请使用性能更佳的接口。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/os-vendor-tags/{{resource_type}}/{{resource_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    云硬盘ID
  --resource_type
    required    string    path    资源类型可以是[volumes, snapshots, backups]中的某一种。
  --tags.key
    required    string    body    标签键。同一资源的key值不能重复。
    最大长度36个字符。
    字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.value
    required    string    body    标签值。
    最大长度43个字符。
    字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
```

## 请求示例

1. 执行 `hcloud EVS CreateTagsByVolulmeIdDT --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CreateTagsByVolulmeIdDT --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": {
      "key": "value",
      "value": "value"
    }
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  },
  "query": {
    "X-Auth-Token": "value"
  }
}
```

```bash
hcloud EVS CreateTagsByVolulmeIdDT --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签键。同一资源的key值不能重复。
    最大长度36个字符。
    字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  tags.[N].value
    string    标签值。
    最大长度43个字符。
    字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": {
    "key_0": "value_0",
    "key_1": "value_1"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "badRequest": {
    "code": 400,
    "message": "Invalid tags: Tags property value contains invalid characters."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
