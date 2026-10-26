# DeleteserviceDiscoveryRules

该接口用于删除服务发现规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`DELETE /v1/{{project_id}}/inv/servicediscoveryrules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --appRulesIds
    required    array<string>    query    发现规则ID，传多个时以逗号分隔。不允许为空。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM DeleteserviceDiscoveryRules/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM DeleteserviceDiscoveryRules/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "appRulesIds": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM DeleteserviceDiscoveryRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorCode
    string    响应码。
  errorMessage
    string    响应信息描述。
  responseStatus
    integer    响应状态码（不再使用）。
  id.[N]
    array<string>    服务发现规则id列表，多AZ配置同步时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorCode": "SVCSTG.INV.2000000",
  "errorMessage": null,
  "id": []
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "SVCSTG.INV.40000118",
  "errorMessage": "Request param is invalid",
  "trace_id": ""
}
```
### 错误响应示例（HTTP 404）

```json
{
  "errorCode": "SVCSTG.INV.4040000",
  "errorMessage": "Inventory does not exists",
  "id": []
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
