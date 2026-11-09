# ListAiGuardInstances

CES回调接口，查询WAF AI Guard下的实例列表。
- 根据namespace和dim_name查询实例
- check模式返回demo数据
- 支持过滤和分页


- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dim_name
    required    string    body    维度名称
  --namespace
    required    string    body    命名空间
  --check
    optional    boolean    body    是否检查模式
  --filter_params.[N].dim_key
    optional    string    body    维度键
  --filter_params.[N].dim_value
    optional    string    body    维度值
  --filter_params.[N].sub_filter_params.name
    optional    string    body    名称
  --limit
    optional    integer    body    限制数量
  --offset
    optional    integer    body    偏移量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ListAiGuardInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListAiGuardInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "check": false,
    "dim_name": "waf_aiguard_instance_id",
    "filter_params": [
      {
        "dim_key": "waf_aiguard_instance_id",
        "dim_value": "app-001",
        "sub_filter_params": {
          "name": "test-app"
        }
      }
    ],
    "limit": 100,
    "namespace": "SYS.WAF",
    "offset": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ListAiGuardInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].{*}.id
    string    AI 应用 ID
  resources.[N].{*}.name
    string    AI 应用名称
  count
    integer    实例数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "resources": [
    {
      "waf_aiguard_instance_id": {
        "id": "app-001",
        "name": "Test App 1"
      }
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
