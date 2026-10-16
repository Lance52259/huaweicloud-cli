# ShowGroup

获取代码组信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/{{project_id}}/groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowGroup/v4 --cli-profile=profileName --project_id=value --group_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ancestor_ids": [
    2111665683,
    2111665684,
    2111665685
  ],
  "ancestor_names": [
    "q",
    "1",
    "2"
  ],
  "creator_id": 9125,
  "description": "",
  "full_name": "1a92b5c48d914f11893ca983d01a1d33 / q / 1 / 2",
  "id": 2111665685,
  "members_count": 2,
  "name": "2",
  "project_id": "1a92b5c48d914f11893ca983d01a1d33",
  "repository_count": 1,
  "star_count": 0,
  "starred": false,
  "subgroup_count": 0,
  "sum": {
    "open_merge_requests_count": 0
  },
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
  "error_msg": "Insufficient permissions. Apply for the required permission and try again."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
