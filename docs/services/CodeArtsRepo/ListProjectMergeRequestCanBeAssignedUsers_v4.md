# ListProjectMergeRequestCanBeAssignedUsers

获取项目审核人或合并人

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/merge-requests/assignee-candidates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListProjectMergeRequestCanBeAssignedUsers/v4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "avatar_path": "",
    "avatar_url": "",
    "email": "",
    "error_message": "",
    "id": 9124,
    "name": "dev_test",
    "name_cn": "dev_test",
    "nick_name": "dev",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "test_tenant",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": ""
  },
  {
    "avatar_path": "",
    "avatar_url": "",
    "email": "",
    "error_message": "",
    "id": 9125,
    "name": "dev_test1",
    "name_cn": "dev_test1",
    "nick_name": "dev1",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "test_tenant1",
    "username": "c369c68f1ff84679b5a8ed904d8bff11",
    "web_url": ""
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
