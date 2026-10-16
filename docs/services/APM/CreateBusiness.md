# CreateBusiness

创建链路追踪应用

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/tracing/business/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --descp
    required    string    body    描述
  --display_name
    required    string    body    CMDB树显示的名称
  --name
    required    string    body    应用名字
  --cmdb_datasource_type
    optional    string    body    默认值为SKYWALKING。
  --eps_id
    optional    string    body    企业项目ID，默认值为“0”，表示默认项目的ID。
```

## 请求示例

1. 执行 `hcloud APM CreateBusiness --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM CreateBusiness --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cmdb_datasource_type": "value",
    "descp": "value",
    "display_name": "value",
    "eps_id": "value",
    "name": "value"
  }
}
```

```bash
hcloud APM CreateBusiness --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    应用的id
  ok
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 404547,
  "ok": "ok"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
