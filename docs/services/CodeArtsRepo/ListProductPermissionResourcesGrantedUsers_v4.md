# ListProductPermissionResourcesGrantedUsers

获取项目下成员列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/members`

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
  --query
    optional    string    query    **参数解释：**
    成员搜索字符串
```

## 请求示例

```bash
hcloud CodeArtsRepo ListProductPermissionResourcesGrantedUsers/v4 --cli-profile=profileName --project_id=value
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
    "email": "a618e34bd5704be3ae3395dfede06041@example.com",
    "iam_id": "a618e34bd5704be3ae3395dfede06041",
    "id": 7574,
    "name": "devcloud_codehub_l00314597_01",
    "name_cn": null,
    "nick_name": "租户管理员租户管理员租户管理员租户管理员租户管理员租户管理员",
    "service_license_status": 1,
    "tenant_name": "devcloud_codehub_l00314597_01",
    "username": "a618e34bd5704be3ae3395dfede06041"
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
