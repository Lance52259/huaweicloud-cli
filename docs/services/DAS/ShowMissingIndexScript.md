# ShowMissingIndexScript

获取缺失索引脚本

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/missing-index/get-missing-index-script`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --equality_columns
    required    string    query    相等列
  --included_columns
    required    string    query    包含列
  --inequality_columns
    required    string    query    不等列
  --object_id
    required    string    query    对象ID
  --table_name
    required    string    query    表名
```

## 请求示例

1. 执行 `hcloud DAS ShowMissingIndexScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowMissingIndexScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "equality_columns": "value",
    "included_columns": "value",
    "inequality_columns": "value",
    "object_id": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud DAS ShowMissingIndexScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  script
    string    索引脚本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
