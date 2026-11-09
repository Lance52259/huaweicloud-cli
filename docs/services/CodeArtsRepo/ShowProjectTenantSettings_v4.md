# ShowProjectTenantSettings

获取租户设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenant/setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    optional    string    query    **参数解释：**
    项目的32位uuid，项目唯一标识，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[查询项目列表](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    project_id传参时表示查询的是项目所有者对应租户的设置
    **取值范围：**
    字符串长度32。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowProjectTenantSettings/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  default_encryption_enabled
    boolean    **参数解释：**
    仓库默认加密设置是否开启。
  encryption_type
    string    **参数解释：**
    租户设置的加密类型。
    **取值范围：**
    KMS,normal,null,当为KMS时表示开启了KMS加密。
  permit_public
    string    **参数解释：**
    允许公共访问。
    **取值范围：**
    allow 允许 deny 拒绝。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "default_encryption_enabled": true,
  "encryption_type": "KMS",
  "permit_public": "allow"
}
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
  "error_code": "DEV-23-50804",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
