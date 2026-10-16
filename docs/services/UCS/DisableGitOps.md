# DisableGitOps

卸载集群gitops插件

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`DELETE /v1/clusters/{{clusterid}}/gitops`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterid
    required    string    path    集群id
```

## 请求示例

```bash
hcloud UCS DisableGitOps --cli-profile=profileName --clusterid=value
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
  "jobID": "d16eb220-0204-470b-9138-e9ca75c9a959"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
