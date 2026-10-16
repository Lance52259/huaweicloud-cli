# ExportUserGroupsNew

以excel文件形式导出用户组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/groups/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_ids.[N]
    optional    array<string>    body    用户组ID列表。有传则与name过滤结果取交集。
  --language
    optional    string    body    语言，用于Excel标题国际化。
    * zh_CN： 中文
    * en_US： 英文
  --name
    optional    string    body    用户组名模糊查询关键字。
```

## 请求示例

1. 执行 `hcloud Workspace ExportUserGroupsNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportUserGroupsNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group_ids": [
      {}
    ],
    "language": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExportUserGroupsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
