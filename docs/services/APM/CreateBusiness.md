# CreateBusiness

创建链路追踪应用

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/tracing/business/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud APM CreateBusiness --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM CreateBusiness --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cmdb_datasource_type": "OTEL",
    "descp": "string",
    "display_name": "string",
    "eps_id": "string",
    "name": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APM CreateBusiness --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
