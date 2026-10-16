# ListTenantEncryptedRepositories

获取当前租户已加密的仓库列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenants/{{tenant_id}}/repo-encryption/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    **参数解释：**
    租户id
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序字段 repoName 仓库名称  ownerName | 仓库所有者名称 ownerName, 不传该字段时不进行排序
  --sort
    optional    string    query    **参数解释：**
    排序顺序 asc顺序 desc逆序
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "tenant_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
[
  {
    "full_path": "WorkspaceSecCP",
    "owner_iam_id": null,
    "owner_id": 9124,
    "owner_name": "CodeHub_beta_dev",
    "owner_nick_name": "dev",
    "owner_tenant_name": "devcloud_codehub_l00314597_01",
    "project_id": "80ffa3ec7a6d4ba9ba33aaddce828d26",
    "project_name": "sec_cz_test",
    "repo_id": 2112117302,
    "repo_name": "WorkspaceSecCP"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
