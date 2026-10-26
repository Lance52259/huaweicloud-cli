# ShowEndpoint

查询endpioint详情

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_id
    required    string    path    Endpoint的ID
  --workspace_id
    required    string    path    Workspace的ID
  --version
    optional    string    query    查询endpoint信息的版本：CURRENT-当前版本，PREVIOUS-上个版本
```

## 请求示例

```bash
hcloud DataArtsFabric ShowEndpoint --cli-profile=profileName --endpoint_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
