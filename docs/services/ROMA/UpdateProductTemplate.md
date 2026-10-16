# UpdateProductTemplate

修改产品模板

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/link/instances/{{instance_id}}/product-templates/{{product_template_id}}`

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
  --name
    required    string    body    产品模板名称，支持中文,英文大小写，数字，下划线和中划线,长度2-64
  --status
    required    integer    body    产品模板状态 0-启用 1-禁用
  --description
    optional    string    body    产品模板描述，长度0-200
```

## 请求示例

1. 执行 `hcloud ROMA UpdateProductTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateProductTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "status": 1
  },
  "path": {
    "instance_id": "value",
    "product_template_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA UpdateProductTemplate --cli-profile=profileName --cli-jsonInput=request.json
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
