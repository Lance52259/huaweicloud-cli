# CheckApisV2

校验API定义。校验API的路径或名称是否已存在

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --api_id
    optional    string    body    需要对比的API ID
  --group_id
    optional    string    body    分组ID。
    
    校验分组下API定义是否重复时必填
  --match_mode
    optional    string    body    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    
    type = path时必填
  --name
    optional    string    body    API名称。
    
    type = name时必填
  --req_method
    optional    string    body    请求方式。
    
    type = path时必填
  --req_uri
    optional    string    body    API的访问地址。
    
    type = path时必填
  --roma_app_id
    optional    string    body    集成应用ID
    
    暂不支持
  --type
    optional    string    body    校验类型：
      - path：路径类型
      - name：名称类型
```

## 请求示例

1. 执行 `hcloud APIG CheckApisV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CheckApisV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_id": "value",
    "group_id": "value",
    "match_mode": "value",
    "name": "value",
    "req_method": "value",
    "req_uri": "value",
    "roma_app_id": "value",
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG CheckApisV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.3202",
  "error_msg": "The API name already exists, api_name:api_demo"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
