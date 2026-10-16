# UpdateReadAndWriteStrategy

修改DDM已关联的数据库实例的读策略。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/action/read-write-strategy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --read_weight
    required    object    body    主数据库实例与只读数据库实例的读权重集合。
```

## 请求示例

1. 执行 `hcloud DDM UpdateReadAndWriteStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM UpdateReadAndWriteStrategy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "read_weight": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM UpdateReadAndWriteStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    操作是否成功。
  instance_id
    string    DDM实例ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "175f5aff-xxxx-xxxx-xxxx-d0858982bbec",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
