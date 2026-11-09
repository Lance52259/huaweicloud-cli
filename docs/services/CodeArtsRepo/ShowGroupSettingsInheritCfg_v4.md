# ShowGroupSettingsInheritCfg

获取代码组继承设置项

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/settings-inherit-cfg`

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
hcloud CodeArtsRepo ShowGroupSettingsInheritCfg/v4 --cli-profile=profileName --group_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  can_update
    boolean    **参数解释：**
    是否可用。
  id
    integer    **参数解释：**
    记录id。
  product_id
    string    **参数解释：**
    项目id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  namespace_id
    integer    **参数解释：**
    代码组id。
  parent_id
    integer    **参数解释：**
    父id。
  ownership
    integer    **参数解释：**
    排序id。
  pbi
    integer    **参数解释：**
    排序id。
  protected_branches
    integer    **参数解释：**
    保护分支策略。
  protected_tags
    integer    **参数解释：**
    保护tag策略。
  push_rules
    integer    **参数解释：**
    推送规则策略。
  change_requests
    integer    **参数解释：**
    cr策略。
  custom_ctrl_items
    integer    **参数解释：**
    排序id。
  reviews
    integer    **参数解释：**
    排序id。
  issues
    integer    **参数解释：**
    issue继承模式。
  cr_evaluation
    integer    **参数解释：**
    排序id。
  e2e_settings
    integer    **参数解释：**
    e2e策略。
  committer_settings
    integer    **参数解释：**
    提交策略。
  webhook_settings
    integer    **参数解释：**
    webhook策略。
  stream_event_settings
    integer    **参数解释：**
    排序id。
  pipeline_settings
    integer    **参数解释：**
    排序id。
  issue_templates
    integer    **参数解释：**
    issue模板继承模式。
  cr_comment_templates
    integer    **参数解释：**
    排序id。
  merge_requests
    integer    **参数解释：**
    排序id。
  mr_branch_policies
    integer    **参数解释：**
    合并请求策略。
  repository_settings
    integer    **参数解释：**
    仓库策略。
  deploy_keys
    integer    **参数解释：**
    部署密钥策略。
  watermark
    integer    **参数解释：**
    水印策略。
  created_at
    string    **参数解释：**
    创建时间。
  update_at
    string    **参数解释：**
    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_update": null,
  "change_requests": 0,
  "committer_settings": 0,
  "cr_comment_templates": 0,
  "cr_evaluation": 0,
  "created_at": "2025-05-22 22:43:07 +0800",
  "custom_ctrl_items": 0,
  "deploy_keys": 1000,
  "e2e_settings": 1000,
  "id": 352996,
  "issue_templates": 0,
  "issues": 0,
  "merge_requests": 1000,
  "mr_branch_policies": 1000,
  "namespace_id": 2111918419,
  "ownership": 0,
  "parent_id": 0,
  "pbi": 0,
  "pipeline_settings": 0,
  "product_id": null,
  "protected_branches": 1000,
  "protected_tags": 1003,
  "push_rules": 1000,
  "repository_settings": 1000,
  "reviews": 0,
  "stream_event_settings": 0,
  "update_at": "2025-05-22 22:43:07 +0800",
  "watermark": 1000,
  "webhook_settings": 1000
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
