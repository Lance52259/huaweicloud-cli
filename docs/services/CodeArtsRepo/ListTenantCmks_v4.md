# ListTenantCmks

获取当前租户的在KMS托管的主密钥CMK列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenants/{{tenant_id}}/repo-encryption/cmks`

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
```

## 请求示例

```bash
hcloud CodeArtsRepo ListTenantCmks/v4 --cli-profile=profileName --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  [N].cmk_key_name
    string    **参数解释：**
    加密主密钥的名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].cmk_key_id
    string    **参数解释：**
    加密主密钥的id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].key_state
    string    **参数解释：**
    加密主密钥key的状态。
    **取值范围：**
    1表示待激活状态,2 表示启用状态,3 表示禁用状态,4 表示计划删除状态,5 表示等待导入状态。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
[
  {
    "cmk_key_id": "7308c1b8-557f-453a-aef7-28643f49cf1e",
    "cmk_key_name": "test111",
    "key_state": "2"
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
