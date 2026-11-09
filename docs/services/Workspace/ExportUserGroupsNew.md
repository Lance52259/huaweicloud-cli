# ExportUserGroupsNew

以excel文件形式导出用户组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/groups/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ExportUserGroupsNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportUserGroupsNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group_ids": [
      {}
    ],
    "language": "zh_CN",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ExportUserGroupsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
