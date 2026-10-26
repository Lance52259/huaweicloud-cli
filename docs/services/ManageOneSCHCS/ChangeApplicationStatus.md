# ChangeApplicationStatus

变更应用状态。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v5.0/applications/{{id}}/change-status`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    应用ID。
  --application_status
    required    string    body    申请状态，取值范围：initialize，running，retired，change，deploy，pre_change，retireing。
  --display_name
    required    string    body    显示名称（长度1-64）。
  --name
    required    string    body    应用标识（长度1-64）。
  --description
    optional    string    body    描述信息。
  --enterprise_project_id
    optional    string    body    企业项目。
  --project_id
    optional    string    body    资源空间。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ChangeApplicationStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ChangeApplicationStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "application_status": "value",
    "description": "value",
    "display_name": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "project_id": "value"
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ChangeApplicationStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
