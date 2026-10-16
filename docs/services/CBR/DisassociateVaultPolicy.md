# DisassociateVaultPolicy

解除存储库绑定的策略。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vaults/{{vault_id}}/dissociatepolicy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault_id
    required    string    path    存储库ID
  --policy_id
    required    string    body    策略ID
```

## 请求示例

```bash
hcloud CBR DisassociateVaultPolicy --cli-profile=profileName --project_id=value --vault_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dissociate_policy.destination_vault_id
    string    目标region的vault ID，仅设置复制策略时有。
  dissociate_policy.policy_id
    string    设置的策略ID
  dissociate_policy.vault_id
    string    设置策略的vault ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dissociate_policy": {
    "policy_id": "7075c397-25a0-43e2-a83a-bb16eaca3ee5",
    "vault_id": "2402058d-8373-4b0a-b848-d3c0dfdc71a8"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
