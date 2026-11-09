# ShowSessionTypes

该接口用于查询会话套餐列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/session-type`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cloud_service_type
    optional    string    body    资源所属云服务类型编码：
    - hws.service.type.vdi
    - hws.service.type.marketplace
  --resource_spec_code
    optional    string    body    资源规格编码。
  --resource_type
    optional    string    body    资源类型:
    -hws.resource.type.workspace.volume： 云办公桌面磁盘
    -hws.resource.type.workspace.desktop： 云办公桌面
    -hws.resource.type.workspace.appstream： 云应用
    -hws.resource.type.workspace.appstreamsession： 云应用多会话
  --session_type
    optional    string    body    会话类型：
    - CPU
    - GPU
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ShowSessionTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ShowSessionTypes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_service_type": "hws.service.type.vdi",
    "resource_spec_code": "workspace.volume.high",
    "resource_type": "hws.resource.type.workspace.session",
    "session_type": "GPU"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ShowSessionTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  session_types.[N].resource_spec_code
    string    资源规格编码。
  session_types.[N].session_type
    string    会话类型：
    - CPU
    - GPU
  session_types.[N].resource_type
    string    资源类型:
    -hws.resource.type.workspace.volume： 云办公桌面磁盘
    -hws.resource.type.workspace.desktop： 云办公桌面
    -hws.resource.type.workspace.appstream： 云应用
    -hws.resource.type.workspace.appstreamsession： 云应用多会话
  session_types.[N].cloud_service_type
    string    资源所属云服务类型编码：
    - hws.service.type.vdi
    - hws.service.type.marketplace
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "session_types": [
    {
      "cloud_service_type": "hws.service.type.vdi",
      "resource_spec_code": "workspace.appstreamsession.premium",
      "resource_type": "hws.resource.type.workspace.appstreamsession",
      "session_type": "GPU"
    },
    {
      "cloud_service_type": "hws.service.type.vdi",
      "resource_spec_code": "workspace.appstreamsession.standard",
      "resource_type": "hws.resource.type.workspace.appstreamsession",
      "session_type": "CPU"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
