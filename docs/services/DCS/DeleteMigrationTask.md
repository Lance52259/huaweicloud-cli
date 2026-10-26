# DeleteMigrationTask

删除数据迁移任务。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/migration-tasks/delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id_list.[N]
    required    array<string>    body    删除的迁移任务ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS DeleteMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS DeleteMigrationTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "task_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS DeleteMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id_list.[N]
    array<string>    删除的迁移任务ID列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id_list": [
    "2fb6b7e2-5eb8-4380-9d60-ce8d12b19aca"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
