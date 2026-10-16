# ExportUsersNew

以excel文件形式导出用户。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/users/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --active_type
    optional    string    body    激活类型，默认为用户激活。
    * USER_ACTIVATE： 用户激活
    * ADMIN_ACTIVATE： 管理员激活
  --description
    optional    string    body    描述，支持模糊查询导出。
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --language
    optional    string    body    语言，默认英文。
    * zh_CN： 中文
    * en_US： 英文
  --user_name
    optional    string    body    桌面用户名，长度范围为1-20，不能包含特殊字符，不能以数字开头。支持模糊查询导出。
  --user_names.[N]
    optional    array<string>    body    桌面用户名列表
```

## 请求示例

1. 执行 `hcloud Workspace ExportUsersNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportUsersNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "active_type": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "language": "value",
    "user_name": "value",
    "user_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExportUsersNew --cli-profile=profileName --cli-jsonInput=request.json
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
