# CreateService

创建服务

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/link/instances/{{instance_id}}/services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --service_name
    required    string    body    服务名称，支持中文,英文大小写，数字，下划线和中划线,长度2-64
  --status
    required    integer    body    服务状态 0-启用 1-停用
  --description
    optional    string    body    服务描述，长度0-200
  --product_id
    optional    integer    body    服务归属的产品ID，产品模板ID和产品ID二选一必填，自动向下取整
  --product_template_id
    optional    integer    body    服务归属的产品模板ID，产品模板ID和产品ID二选一必填，自动向下取整
```

## 请求示例

1. 执行 `hcloud ROMA CreateService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "product_id": 1,
    "product_template_id": 1,
    "service_name": "value",
    "status": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CreateService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  product_template_id
    integer    服务归属的产品模板ID
  product_id
    integer    服务归属的产品ID
  service_id
    integer    服务ID
  service_name
    string    服务名称，支持中文,英文大小写，数字，下划线和中划线,长度2-64
  description
    string    服务描述，长度0-200
  status
    integer    服务状态 0-启用 1-停用
  created_user.user_id
    string    用户ID
  created_user.user_name
    string    用户名
  last_updated_user.user_id
    string    用户ID
  last_updated_user.user_name
    string    用户名
  created_datetime
    integer    创建时间止，格式timestamp(ms)，使用UTC时区
  last_updated_datetime
    integer    最后修改时间止，格式timestamp(ms)，使用UTC时区
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_datetime": 1607502702474,
  "created_user": {
    "user_id": null,
    "user_name": "user"
  },
  "description": null,
  "last_updated_datetime": 1607572282845,
  "last_updated_user": {
    "user_id": null,
    "user_name": "user"
  },
  "product_id": 122893,
  "product_template_id": null,
  "service_id": 10190,
  "service_name": "s1",
  "status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
