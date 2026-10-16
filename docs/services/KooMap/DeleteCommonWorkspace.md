# DeleteCommonWorkspace

该接口用于删除一个工作共享空间。在删除之前，必须保证空间未被置顶且空间内没有任务，否则会删除失败。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`DELETE /v1/workspaces/{{workspace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    待删除的工作共享空间ID。
  --
    optional    object    body    -
```

## 请求示例

1. 执行 `hcloud KooMap DeleteCommonWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap DeleteCommonWorkspace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud KooMap DeleteCommonWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
true
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
