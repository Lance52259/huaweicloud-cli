# TransferRepository

将仓库转移到其他代码组

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/transfer`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --namespace
    optional    string    body    **参数解释：**
    命名空间路径。
    **约束限制：**
    必填。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo TransferRepository/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "archived": false,
  "created_at": "2025-12-23T11:03:25+08:00",
  "creator_id": 7574,
  "default_branch": "master",
  "description": "",
  "develop_mode": "normal",
  "empty_repo": null,
  "forks_count": 0,
  "http_url_to_repo": "https://test.com/85983ce3309e4d06a2c5b48ce938c9b2/gg1/rr.git",
  "id": 2112082075,
  "last_activity_at": "2025-12-23T11:03:25+08:00",
  "merge_method": "merge",
  "moderation_result": true,
  "name": "rr",
  "name_with_namespace": "85983ce3309e4d06a2c5b48ce938c9b2 / gg1 / rr",
  "namespace": {
    "develop_mode": "normal",
    "enable_file_control": null,
    "full_name": null,
    "full_path": "85983ce3309e4d06a2c5b48ce938c9b2/gg1",
    "id": 2111955247,
    "kind": "group",
    "name": "gg1",
    "owner_id": null,
    "parent_id": 2111945387,
    "path": "gg1",
    "visibility_level": 0
  },
  "only_allow_merge_if_all_discussions_are_resolved": false,
  "only_allow_merge_if_pipeline_succeeds": false,
  "open_merge_requests_count": null,
  "owner": {
    "id": 7574,
    "name": "user",
    "name_cn": "user",
    "nick_name": "user",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "user",
    "username": "a618e34bd5704be3ae3395dfede06041"
  },
  "path": "rr",
  "path_with_namespace": "85983ce3309e4d06a2c5b48ce938c9b2/gg1/rr",
  "project_id": "85983ce3309e4d06a2c5b48ce938c9b2",
  "project_name": "encrypt_testsecurity_tag_code",
  "security": "internal",
  "ssh_url_to_repo": "git@test.com:85983ce3309e4d06a2c5b48ce938c9b2/gg1/rr.git",
  "star_count": 0,
  "starred": null,
  "updated_at": "2025-12-23T03:28:13+08:00",
  "visibility": "private"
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
