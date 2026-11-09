# ShowGroupInheritSetting

获取代码组继承设置项

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/inherit-setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowGroupInheritSetting/v4 --cli-profile=profileName --group_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    **参数解释：**
    设置源类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - protected_branches，保护分支设置。
    - protected_tags，保护Tag设置。
    - repository_settings，仓库设置。
    - push_rules，提交规则设置。
    - merge_requests，合并请求设置。
    - e2e_settings，E2E设置。
    - watermark，水印设置。
    - webhook_settings，webhook设置。
    - mr_branch_policies，合并分支策略设置。
    - reviews，检视设置。
    - deploy_keys，部署参数设置。
    **默认取值：**
    不涉及。
  [N].inherit_mod
    string    **参数解释：**
    继承设置。
    **约束限制：**
    不涉及。
    **取值范围：**
    - force_inherit，强制继承配置。
    - custom，使用当前配置。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "inherit_mod": "custom",
    "name": "protected_branches"
  },
  {
    "inherit_mod": "custom",
    "name": "protected_tags"
  },
  {
    "inherit_mod": "inherit",
    "name": "repository_settings"
  },
  {
    "inherit_mod": "inherit",
    "name": "push_rules"
  },
  {
    "inherit_mod": "inherit",
    "name": "merge_requests"
  },
  {
    "inherit_mod": "inherit",
    "name": "e2e_settings"
  },
  {
    "inherit_mod": "inherit",
    "name": "watermark"
  },
  {
    "inherit_mod": "inherit",
    "name": "webhook_settings"
  },
  {
    "inherit_mod": "inherit",
    "name": "mr_branch_policies"
  },
  {
    "inherit_mod": "inherit",
    "name": "reviews"
  },
  {
    "inherit_mod": "inherit",
    "name": "deploy_keys"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found. Group Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
