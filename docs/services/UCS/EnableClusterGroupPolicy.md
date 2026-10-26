# EnableClusterGroupPolicy

舰队启用策略中心

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups/{{clustergroupid}}/policy`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --clustergroupid
    required    string    path    容器舰队id
  --retry
    optional    string    query    重试启动策略管理功能
```

## 请求示例

```bash
hcloud UCS EnableClusterGroupPolicy --cli-profile=profileName --clustergroupid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  jobID
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "jobID": "19053556-483f-4f54-808d-af633690131d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
