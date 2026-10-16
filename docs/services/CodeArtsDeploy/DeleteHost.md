# DeleteHost

根据主机id删除主机集群下主机。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`DELETE /v1/resources/host-groups/{{group_id}}/hosts/{{host_id}}`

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
hcloud CodeArtsDeploy DeleteHost --cli-profile=profileName --group_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  id
    string    主机id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "a94facdc4b1e40d799dbe6de91167072",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
