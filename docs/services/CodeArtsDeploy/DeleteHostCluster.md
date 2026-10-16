# DeleteHostCluster

根据主机集群id删除主机集群。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`DELETE /v1/resources/host-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
```

## 请求示例

```bash
hcloud CodeArtsDeploy DeleteHostCluster --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  id
    string    主机集群id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "f8421b5e91684258afc1d92ec46f67a2",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
