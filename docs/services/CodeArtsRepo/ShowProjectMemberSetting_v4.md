# ShowProjectMemberSetting

获取项目成员设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/member-setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
hcloud CodeArtsRepo ShowProjectMemberSetting/v4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  product_id
    string    **参数解释：**
    项目id
    **取值范围：**
    字符串长度不少于1，不超过1000。
  sync_enabled
    boolean    **参数解释：**
    同步开关
  sync_all_role_enabled
    boolean    **参数解释：**
    同步所有角色开关
  role_sync.[N].id
    integer    **参数解释：**
    角色记录id。
  role_sync.[N].role_id
    string    **参数解释：**
    角色id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  role_sync.[N].role_sync_enabled
    boolean    **参数解释：**
    角色同步开关。
  role_sync.[N].role_name
    string    **参数解释：**
    角色名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  role_sync.[N].role_type
    string    **参数解释：**
    角色类型。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  role_sync.[N].role_chinese_name
    string    **参数解释：**
    角色中文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  role_sync.[N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  role_sync.[N].updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "product_id": "66d26441a9a24158af9db7603f1e0937",
  "role_sync": [
    {
      "created_at": 1745289920273,
      "id": 11588179,
      "role_chinese_name": "项目经理",
      "role_id": "d4b6fd9af7e34b168de2fef683058f13",
      "role_name": "Project manager",
      "role_sync_enabled": true,
      "role_type": "template-customized-inst",
      "updated_at": 1745289920273
    },
    {
      "created_at": 1745289920268,
      "id": 11588178,
      "role_chinese_name": "产品经理",
      "role_id": "f7b9f99aa0d94dc595aef01d2ed661a9",
      "role_name": "Product manager",
      "role_sync_enabled": false,
      "role_type": "template-customized-inst",
      "updated_at": 1745289920268
    }
  ],
  "sync_enabled": true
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
