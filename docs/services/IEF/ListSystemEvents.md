# ListSystemEvents

查询系统订阅列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/routemgr/exchanger/systemevents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --limit
    optional    integer    query    查询返回记录的数量限制
  --name
    optional    string    query    系统订阅名称
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

1. 执行 `hcloud IEF ListSystemEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListSystemEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud IEF ListSystemEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数目
  systemevents.[N].id
    string    系统订阅事件ID
  systemevents.[N].name
    string    系统订阅事件名称。只允许小写英文字符、数字、下划线、中划线，最大长度64，同一个账号中创建的系统订阅和消息规则名唯一
  systemevents.[N].project_id
    string    系统订阅事件所属项目ID
  systemevents.[N].created_at
    string    创建时间
  systemevents.[N].updated_at
    string    更新时间
  systemevents.[N].description
    string    描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  systemevents.[N].in_using
    boolean    是否启用系统订阅规则，默认为true（启用）
  systemevents.[N].events
    string    系统订阅事件主题。每个主题由“{边缘资源}/{操作}”组成，多个主题使用逗号（,）进行分隔，支持如下主题：
    - edgeNode/offline：节点离线
    - edgeNode/online：节点上线
    - edgeNode/all：节点离线+节点上线
    - deployment/created：容器应用创建
    - deployment/updated：容器应用更新
    - deployment/deleted：容器应用删除
    - deployment/all：容器应用创建+更新+删除
    - instance/created：应用实例创建
    - instance/updated：应用实例更新
    - instance/deleted：应用实例删除
    - instance/all：应用实例创建+更新+删除
  systemevents.[N].target.created_at
    string    创建时间
  systemevents.[N].target.description
    string    端点描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  systemevents.[N].target.id
    string    端点ID
  systemevents.[N].target.ief_instance_id
    string    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  systemevents.[N].target.is_shared
    boolean    是否共享
  systemevents.[N].target.name
    string    端点名称，只允许中文字符、英文字符、数字、下划线、中划线，最大长度64
    同一个账号中创建的端点名唯一
  systemevents.[N].target.project_id
    string    项目ID
  systemevents.[N].target.properties.{*}
    object    端点的属性，端点需要对外展示的属性，示例：
    - dis:
    {"domain_id":"user's domain id"}
    - servicebus:
    {"service_port":8080}
    - apigw:
    {"domain_id":"user's domain id"}
  systemevents.[N].target.type
    string    端点类型。枚举值：
    - dis
    - servicebus
    - apigw
  systemevents.[N].target.updated_at
    string    更新时间
  systemevents.[N].target_resource.{*}
    string    目的端点资源属性
  systemevents.[N].success_messages
    integer    成功次数
  systemevents.[N].fail_messages
    integer    失败次数
  systemevents.[N].delete_at
    integer    删除时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "systemevents": [
    {
      "created_at": "2022-09-14T17:20:43.642043+08:00",
      "delete_at": 0,
      "description": "",
      "events": "edgeNode/offline",
      "fail_messages": 14,
      "id": "e99ec7d8-82ab-4950-a05b-0e3fcefb4b38",
      "in_using": true,
      "name": "test1",
      "project_id": "xxx",
      "success_messages": 0,
      "target": {
        "created_at": "2022-09-14T15:44:04.755785+08:00",
        "description": "",
        "id": "0ee2e86e-1912-4144-be5a-d9153347d8c2",
        "ief_instance_id": "",
        "is_shared": false,
        "name": "test-huyurui",
        "project_id": "xxxx",
        "properties": {
          "domain_id": "d0857ebddc514a7381c3673363e61337"
        },
        "type": "apigw",
        "updated_at": "2022-09-14T15:44:04.755785+08:00"
      },
      "target_resource": {
        "resource": "xxxx"
      },
      "updated_at": "2022-09-14T17:20:43.642043+08:00"
    },
    {
      "created_at": "2022-08-27T12:40:55.875613+08:00",
      "delete_at": 0,
      "description": "",
      "events": "instance/created",
      "fail_messages": 23,
      "id": "8683a0db-54ad-43a7-bbda-9937d1abe117",
      "in_using": true,
      "name": "instcreated",
      "project_id": "xxxx",
      "success_messages": 0,
      "target": {
        "created_at": "2022-06-02T11:15:26.29972+08:00",
        "description": "",
        "id": "591ba510-8c62-41b8-a0c3-d94262ef97ef",
        "ief_instance_id": "a",
        "is_shared": false,
        "name": "apigw",
        "project_id": "xxxxx",
        "properties": {
          "domain_id": "d0857ebddc514a7381c3673363e61337"
        },
        "type": "apigw",
        "updated_at": "2022-06-02T11:15:26.29972+08:00"
      },
      "target_resource": {
        "resource": "xxxxx"
      },
      "updated_at": "2022-08-27T12:40:55.875613+08:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
