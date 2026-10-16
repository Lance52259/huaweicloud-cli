# UpdateUserTag

编辑用户标签

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/tags/{{tag_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tag_id
    required    string    path    tag_id
  --name
    required    string    body    name
  --type
    required    string    body    用户或用户组
  --description
    optional    string    body    description
```

## 请求示例

1. 执行 `hcloud DataArtsInsight UpdateUserTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight UpdateUserTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "tag_id": "value"
  }
}
```

```bash
hcloud DataArtsInsight UpdateUserTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    boolean    是否成功。 true, false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
