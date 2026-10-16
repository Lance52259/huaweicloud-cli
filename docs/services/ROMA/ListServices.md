# ListServices

查询服务

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --created_date_end
    optional    integer    query    创建时间截止，格式timestamp(ms)。使用UTC时区
  --created_date_start
    optional    integer    query    创建时间起始，格式timestamp(ms)，使用UTC时区
  --created_user_name
    optional    string    query    创建用户名
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --product_id
    optional    integer    query    归属产品ID，product_template_id和product_id二选一
  --product_template_id
    optional    integer    query    归属产品模板ID，product_template_id和product_id二选一
  --service_id
    optional    integer    query    服务ID
  --service_name
    optional    string    query    服务名称
```

## 请求示例

1. 执行 `hcloud ROMA ListServices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListServices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "created_date_end": 1,
    "created_date_start": 1,
    "created_user_name": "value",
    "limit": 1,
    "offset": 1,
    "product_id": 1,
    "product_template_id": 1,
    "service_id": 1,
    "service_name": "value"
  }
}
```

```bash
hcloud ROMA ListServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本次返回数量
  items.[N].product_template_id
    integer    服务归属的产品模板ID
  items.[N].product_id
    integer    服务归属的产品ID
  items.[N].service_id
    integer    服务ID
  items.[N].service_name
    string    服务名称，支持中文,英文大小写，数字，下划线和中划线,长度2-64
  items.[N].description
    string    服务描述，长度0-200
  items.[N].status
    integer    服务状态 0-启用 1-停用
  items.[N].created_user.user_id
    string    用户ID
  items.[N].created_user.user_name
    string    用户名
  items.[N].last_updated_user.user_id
    string    用户ID
  items.[N].last_updated_user.user_name
    string    用户名
  items.[N].created_datetime
    integer    创建时间止，格式timestamp(ms)，使用UTC时区
  items.[N].last_updated_datetime
    integer    最后修改时间止，格式timestamp(ms)，使用UTC时区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
