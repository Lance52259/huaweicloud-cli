# ShowProjectGeneralPolicy

获取指定项目的基本设置信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/policies/general`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowProjectGeneralPolicy/v4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
