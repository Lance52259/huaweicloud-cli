# ShowGroupsInherit

获取代码组的继承设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/inherit`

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
  --setting_type
    required    string    query    **参数解释：**
    必填项，设置类型protected_branches保护分支 protected_tags保护tag push_rules推送规则 merge_requests合并请求 mr_branch_policies合并分支 reviews检视意见 e2e_settings e2e设置 webhook_settings hook设置 deploy_keys 部署key watermark水印 repository_settings仓库设置。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowGroupsInherit/v4 --cli-profile=profileName --group_id=1 --setting_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  group_id
    string    **参数解释：**
    代码组id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  source_setting
    string    **参数解释：**
    资源类型设置。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  project_id
    string    **参数解释：**
    项目id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  upward_inherit_editable
    boolean    **参数解释：**
    向上继承是否可编辑。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "group_id": 2111919928,
  "project_id": "c65b44ca43b04961860e728cb91acfc6",
  "source_setting": "group",
  "upward_inherit_editable": true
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
