# ShowGroupSettingsInheritCfg

获取代码组继承设置项

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/settings-inherit-cfg`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
