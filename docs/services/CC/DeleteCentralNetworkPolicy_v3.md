# DeleteCentralNetworkPolicy

删除中心网络策略版本。您无法删除正在被应用的中心策略。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies/{{policy_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --policy_id
    required    string    path    网络策略ID。
```

## 请求示例

```bash
hcloud CC DeleteCentralNetworkPolicy/v3 --cli-profile=profileName --central_network_id=value --domain_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
