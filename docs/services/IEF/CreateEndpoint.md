# CreateEndpoint

创建一个端点

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/routemgr/endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --endpoint.description
    optional    string    body    端点描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  --endpoint.ief_instance_id
    optional    string    body    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  --endpoint.name
    optional    string    body    端点名称，只允许中文字符、英文字符、数字、下划线、中划线，最大长度64
    同一个账号中创建的端点名唯一
  --endpoint.properties.{*}
    optional    string    body    端点的属性，端点需要对外展示的属性，示例：
    - dis:
    {"domain_id":"user's domain id"}
    - servicebus:
    {"service_port":8080}
    - apigw:
    {"domain_id":"user's domain id"}
  --endpoint.type
    optional    string    body    端点类型
    枚举值：
    - dis
    - servicebus
    - apigw
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF CreateEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateEndpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "endpoint": {
      "description": "string",
      "ief_instance_id": "string",
      "name": "string",
      "properties": {
        "{*}": "value"
      },
      "type": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  endpoint.created_at
    string    创建时间
  endpoint.description
    string    端点描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  endpoint.id
    string    端点ID
  endpoint.ief_instance_id
    string    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  endpoint.is_shared
    boolean    是否共享
  endpoint.name
    string    端点名称，只允许中文字符、英文字符、数字、下划线、中划线，最大长度64
    同一个账号中创建的端点名唯一
  endpoint.project_id
    string    项目ID
  endpoint.properties.{*}
    object    端点的属性，端点需要对外展示的属性，示例：
    - dis:
    {"domain_id":"user's domain id"}
    - servicebus:
    {"service_port":8080}
    - apigw:
    {"domain_id":"user's domain id"}
  endpoint.type
    string    端点类型。枚举值：
    - dis
    - servicebus
    - apigw
  endpoint.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "endpoint": {
    "created_at": "2022-09-07T11:02:26Z",
    "description": "",
    "id": "add32d8b-eed1-40a6-8538-5ac66d8e0681",
    "ief_instance_id": "",
    "is_shared": false,
    "name": "dis_example",
    "project_id": "ed202955e111444e8ced21a1bd75fc59",
    "properties": {
      "domain_id": "8fd3691d01f44badab03e28d81abd4ff"
    },
    "type": "dis",
    "updated_at": "2022-09-07T11:02:26Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
