# DeleteServiceVersion

根据serviceId和versionId删除service版本

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`DELETE /v1/workspaces/{{workspace_id}}/services/{{service_id}}/versions/{{version_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    Service ID
  --version_id
    required    string    path    Version ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud DataArtsFabric DeleteServiceVersion --cli-profile=profileName --service_id=value --version_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
