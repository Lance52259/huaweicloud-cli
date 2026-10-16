# ListEndpoints

获取所有的端点详情。
如果不携带任何检索参数，将返回该租户的所有端点信息和系统中所有的共享端点。
如果同时指定is_shared=true和其他参数，同样还会对name、type进行过滤。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/routemgr/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --is_shared
    optional    string    query    端点是否共享
  --limit
    optional    integer    query    查询返回记录的数量限制
  --name
    optional    string    query    端点名称
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
  --type
    optional    string    query    端点类型
    枚举值：
    - dis
    - servicebus
    - apigw
```

## 请求示例

1. 执行 `hcloud IEF ListEndpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListEndpoints --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_shared": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud IEF ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoints.[N].created_at
    string    创建时间
  endpoints.[N].description
    string    端点描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  endpoints.[N].id
    string    端点ID
  endpoints.[N].ief_instance_id
    string    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  endpoints.[N].is_shared
    boolean    是否共享
  endpoints.[N].name
    string    端点名称，只允许中文字符、英文字符、数字、下划线、中划线，最大长度64
    同一个账号中创建的端点名唯一
  endpoints.[N].project_id
    string    项目ID
  endpoints.[N].properties.{*}
    object    端点的属性，端点需要对外展示的属性，示例：
    - dis:
    {"domain_id":"user's domain id"}
    - servicebus:
    {"service_port":8080}
    - apigw:
    {"domain_id":"user's domain id"}
  endpoints.[N].type
    string    端点类型。枚举值：
    - dis
    - servicebus
    - apigw
  endpoints.[N].updated_at
    string    更新时间
  count
    integer    满足条件的端点个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "created_at": "2022-04-29T18:27:28.048855+08:00",
      "description": "",
      "id": "94150bf3-457e-4c93-8cd1-7cd3b203634b",
      "ief_instance_id": "38898a99-d67c-41f8-a8cb-8c53d6d297ba",
      "is_shared": true,
      "name": "SystemREST",
      "project_id": "ed202955e111444e8ced21a1bd75fc59",
      "properties": {
        "public": "stargate-elb.ief-system.svc.cluster.local"
      },
      "type": "rest",
      "updated_at": "2022-04-29T18:27:28.048855+08:00"
    },
    {
      "created_at": "2021-05-12T20:39:34.553763+08:00",
      "description": "",
      "id": "383b985e-402b-4ed0-924c-911a787ff9b7",
      "ief_instance_id": "default",
      "is_shared": true,
      "name": "SystemEventBus",
      "project_id": "op_svc_ief_container1",
      "properties": {},
      "type": "eventbus",
      "updated_at": "2022-09-02T17:11:55.792879+08:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
