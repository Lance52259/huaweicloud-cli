# BatchSaveAuth

批量保存、修改、删除指定自研的协同授权规则。

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/authorization/cooperate-authorization/rules/batch-save`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --[N].auth_id
    optional    string    body    授权主体id
  --[N].auth_level
    optional    string    body    授权主体级别。 user, group
  --[N].authority
    optional    string    body    权限点， edit, export, use, read
  --[N].resource_id
    optional    string    body    资源id
  --[N].resource_type
    optional    string    body    资源类型，目前有datasource, dataset, dashboard, screen
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsInsight BatchSaveAuth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight BatchSaveAuth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_id": "de9cb4a863a94b0ba2887b80dc18d273",
    "auth_level": "user",
    "authority": "edit",
    "resource_id": "d0d7919c-4e87-462e-bb32-da82bf8be44e",
    "resource_type": "dashboard"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsInsight BatchSaveAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    通用Message结构体的消息内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
