# ShowServiceInstanceDetail

查看部署后的Service实例的详情

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/services/instances/{{instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    path    实例的Id
  --workspace_id
    required    string    path    Workspace的ID
```

## 请求示例

```bash
hcloud DataArtsFabricEp ShowServiceInstanceDetail --cli-profile=profileName --instance_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
