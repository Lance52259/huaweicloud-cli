# ShowProjectMemberSetting

获取项目成员设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/member-setting`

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
hcloud CodeArtsRepo ShowProjectMemberSetting/v4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
