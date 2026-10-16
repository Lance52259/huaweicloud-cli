# ShowEndPointDetail

查询一个端点的详情

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/routemgr/endpoints/{{endpoint_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --endpoint_id
    required    string    path    端点ID
```

## 请求示例

```bash
hcloud IEF ShowEndPointDetail --cli-profile=profileName --project_id=value --endpoint_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "endpoint": {
    "created_at": "2021-04-20T22:02:34.604985+08:00",
    "description": "",
    "id": "6bf2fda9-810c-40ed-8623-ff9396fe357d",
    "ief_instance_id": "default",
    "is_shared": true,
    "name": "SystemEventBus",
    "project_id": "op_svc_ief_container1",
    "properties": {},
    "type": "eventbus",
    "updated_at": "2022-09-09T10:48:32.293802+08:00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
