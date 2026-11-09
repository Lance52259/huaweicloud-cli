# ListGroupPermissionResources

获取代码组权限资源点列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/permissions/resources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --scope
    optional    string    query    **参数解释：**
    创建资源类型。
    **约束限制：**
    - group 代码组。
    - project  项目。
    - all 代码组和项目
```

## 请求示例

```bash
hcloud CodeArtsRepo ListGroupPermissionResources/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  use_project_permission
    boolean    **参数解释：**
    是否使用项目权限。
  resources.[N].id
    integer    **参数解释：**
    资源id。
  resources.[N].name
    string    **参数解释：**
    资源名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  resources.[N].name_cn
    string    **参数解释：**
    资源中文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  resources.[N].resource_name_display
    string    **参数解释：**
    禁用资源名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  resources.[N].resource_name_cn_display
    string    **参数解释：**
    禁用资源中文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  resources.[N].path
    string    **参数解释：**
    权限路径。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  resources.[N].scope
    string    **参数解释：**
    资源类型。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  resources.[N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  resources.[N].updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "created_at": "2023-09-12T22:49:09+08:00",
      "id": 1,
      "name": "repository",
      "name_cn": "仓库",
      "path": "/codeartsrepo/repo/repository/*",
      "updated_at": "2023-09-12T22:49:09+08:00"
    },
    {
      "created_at": "2023-09-12T22:49:09+08:00",
      "id": 2,
      "name": "code",
      "name_cn": "代码",
      "path": "/codeartsrepo/repo/code/*",
      "updated_at": "2023-09-12T22:49:09+08:00"
    }
  ]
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
