# ShowProductTemplate

查询产品模板详情

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/product-templates/{{product_template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --product_template_id
    required    integer    path    产品模板ID
```

## 请求示例

```bash
hcloud ROMA ShowProductTemplate --cli-profile=profileName --project_id=value --instance_id=value --product_template_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    产品模板ID
  name
    string    产品模板名称
  description
    string    产品模板描述
  status
    integer    产品模板状态 0-启用 1-停用
  created_user.user_id
    string    用户ID
  created_user.user_name
    string    用户名
  last_updated_user.user_id
    string    用户ID
  last_updated_user.user_name
    string    用户名
  created_datetime
    integer    创建时间，timestamp(ms)，使用UTC时区
  last_updated_datetime
    integer    最后修改时间，timestamp(ms)，使用UTC时区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "createdUser": {
    "user_id": null,
    "user_name": "user"
  },
  "created_datetime": 1607303564596,
  "description": "description",
  "id": 2235,
  "lastUpdatedUser": {
    "user_id": null,
    "user_name": "user"
  },
  "last_updated_datetime": 1607571061057,
  "name": "template",
  "status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
