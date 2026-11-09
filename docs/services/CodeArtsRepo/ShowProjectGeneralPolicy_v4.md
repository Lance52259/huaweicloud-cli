# ShowProjectGeneralPolicy

获取指定项目的基本设置信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/policies/general`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowProjectGeneralPolicy/v4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disable_fork
    boolean    **参数解释：**
    是否禁用fork。
  forbidden_developer_create_branch
    boolean    **参数解释：**
    是否禁止开发者创建分支。
  forbidden_developer_create_tag
    boolean    **参数解释：**
    是否禁用开发者创建tag。
  forbidden_committer_create_branch
    boolean    **参数解释：**
    禁止开发者创建标签。
  branch_name_regex
    string    **参数解释：**
    分支名称正则表达式。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  tag_name_regex
    string    **参数解释：**
    标签名正则表达式。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  generate_pre_merge_ref
    boolean    **参数解释：**
    生成合并请求预合并。
  forbidden_gitlab_access
    boolean    **参数解释：**
    是否禁止repo访问。
  rebase_disable_trigger_webhook
    boolean    **参数解释：**
    MR rebase是否禁止触发webhook事件。
  open_gpg_verified
    boolean    **参数解释：**
    是否开启gpg公钥验证。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branch_name_regex": null,
  "disable_fork": false,
  "forbidden_committer_create_branch": null,
  "forbidden_developer_create_branch": false,
  "forbidden_developer_create_tag": false,
  "forbidden_gitlab_access": null,
  "generate_pre_merge_ref": false,
  "open_gpg_verified": null,
  "rebase_disable_trigger_webhook": null,
  "tag_name_regex": null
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
  "error_msg": "Project Not Found。Project Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
