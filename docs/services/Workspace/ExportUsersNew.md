# ExportUsersNew

以excel文件形式导出用户。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/users/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ExportUsersNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportUsersNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "active_type": "admin_activate",
    "description": "string",
    "enterprise_project_id": "string",
    "language": "zh_CN",
    "user_name": "string",
    "user_names": [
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
hcloud Workspace ExportUsersNew --cli-profile=profileName --cli-jsonInput=request.json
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
