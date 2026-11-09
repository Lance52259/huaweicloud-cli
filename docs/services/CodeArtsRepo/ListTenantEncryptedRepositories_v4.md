# ListTenantEncryptedRepositories

获取当前租户已加密的仓库列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenants/{{tenant_id}}/repo-encryption/repositories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  [N].repo_id
    integer    **参数解释：**
    代码仓id。
  [N].repo_name
    string    **参数解释：**
    代码仓名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].full_path
    string    **参数解释：**
    代码仓全路径。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].project_id
    string    **参数解释：**
    项目id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].project_name
    string    **参数解释：**
    项目名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].owner_id
    integer    **参数解释：**
    代码仓所有者id。
  [N].owner_iam_id
    string    **参数解释：**
    代码仓所有者iamId。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].owner_tenant_name
    string    **参数解释：**
    代码仓所有者租户id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].owner_nick_name
    string    **参数解释：**
    代码仓所有者昵称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].owner_name
    string    **参数解释：**
    代码仓所有者名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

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
