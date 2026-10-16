# DeleteDeploymentHost

根据主机id删除主机。该接口于2024年9月30日后不再维护。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`DELETE /v2/host-groups/{{group_id}}/hosts/{{host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
  --host_id
    required    string    path    主机id
```

## 请求示例

```bash
hcloud CodeArtsDeploy DeleteDeploymentHost --cli-profile=profileName --group_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_id
    string    主机id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host_id": "300d6d2e53624d0da08b182099ad10f7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
