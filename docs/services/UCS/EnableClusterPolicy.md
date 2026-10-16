# EnableClusterPolicy

集群启用策略中心

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clusters/{{clusterid}}/policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterid
    required    string    path    集群id
  --retry
    optional    string    query    重试启动策略中心
```

## 请求示例

```bash
hcloud UCS EnableClusterPolicy --cli-profile=profileName --clusterid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobID
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobID": "5a61ec6b-16d0-4232-839a-3da995a73e4d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
