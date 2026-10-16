# AssociateVaultPolicy

为存储库设置策略。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vaults/{{vault_id}}/associatepolicy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault_id
    required    string    path    存储库ID
  --add_policy_ids.[N]
    optional    array<string>    body    多策略场景下，绑定新策略的id列表。policy_id字段与add_policy_ids字段在一次请求中有且只有一个。
  --destination_vault_id
    optional    string    body    目标vault ID , 只有设置复制策略时使用，而且必传
  --policy_id
    optional    string    body    策略ID。policy_id字段与add_policy_ids字段在一次请求中有且只有一个。
```

## 请求示例

1. 执行 `hcloud CBR AssociateVaultPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR AssociateVaultPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add_policy_ids": [
      {}
    ],
    "destination_vault_id": "value",
    "policy_id": "value"
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR AssociateVaultPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  associate_policy.destination_vault_id
    string    目标region的vault ID，仅设置复制策略时有。
  associate_policy.policy_id
    string    设置的策略ID
  associate_policy.vault_id
    string    设置策略的vault ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "associate_policy": {
    "policy_id": "7075c397-25a0-43e2-a83a-bb16eaca3ee5",
    "vault_id": "2402058d-8373-4b0a-b848-d3c0dfdc71a8"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
