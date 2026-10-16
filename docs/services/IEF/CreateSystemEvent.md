# CreateSystemEvent

创建系统订阅

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/routemgr/exchanger/systemevents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --systemevent.description
    optional    string    body    描述。最大长度255，不允许^~#$%&*<>()[]{}'"\
  --systemevent.events
    optional    string    body    系统订阅主题。每个主题由“{边缘资源}/{操作}”组成，多个主题使用逗号（,）进行分隔，支持如下主题：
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
  --systemevent.name
    optional    string    body    系统订阅名称。只允许小写英文字符、数字、下划线、中划线，最大长度64，同一个账号中创建的系统订阅和消息规则名唯一
  --systemevent.target
    optional    string    body    目的端点ID
  --systemevent.target_resource.resource
    optional    string    body    消息端点资源。 示例：- dis: {"channel": "dis channel name"} - servicebus: {"path": "/request path"} - apigw: {"resource": "http://ssss.com"} - eventbus: {"topic": "/xxxx"}
```

## 请求示例

1. 执行 `hcloud IEF CreateSystemEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateSystemEvent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "systemevent": {
      "description": "value",
      "events": "value",
      "name": "value",
      "target": "value",
      "target_resource": {
        "resource": "value"
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IEF CreateSystemEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  systemevent.id
    string    系统订阅事件ID
  systemevent.name
    string    系统订阅事件名称。只允许小写英文字符、数字、下划线、中划线，最大长度64，同一个账号中创建的系统订阅和消息规则名唯一
  systemevent.project_id
    string    系统订阅事件所属项目ID
  systemevent.created_at
    string    创建时间
  systemevent.updated_at
    string    更新时间
  systemevent.description
    string    描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  systemevent.in_using
    boolean    是否启用系统订阅规则，默认为true（启用）
  systemevent.events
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
  systemevent.target.created_at
    string    创建时间
  systemevent.target.description
    string    端点描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  systemevent.target.id
    string    端点ID
  systemevent.target.ief_instance_id
    string    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  systemevent.target.is_shared
    boolean    是否共享
  systemevent.target.name
    string    端点名称，只允许中文字符、英文字符、数字、下划线、中划线，最大长度64
    同一个账号中创建的端点名唯一
  systemevent.target.project_id
    string    项目ID
  systemevent.target.properties.{*}
    object    端点的属性，端点需要对外展示的属性，示例：
    - dis:
    {"domain_id":"user's domain id"}
    - servicebus:
    {"service_port":8080}
    - apigw:
    {"domain_id":"user's domain id"}
  systemevent.target.type
    string    端点类型。枚举值：
    - dis
    - servicebus
    - apigw
  systemevent.target.updated_at
    string    更新时间
  systemevent.target_resource.{*}
    string    目的端点资源属性
  systemevent.success_messages
    integer    成功次数
  systemevent.fail_messages
    integer    失败次数
  systemevent.delete_at
    integer    删除时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "systemevent": {
    "created_at": "2022-11-02T07:17:01.372735871Z",
    "delete_at": 0,
    "description": "",
    "events": "edgeNode/online",
    "fail_messages": 0,
    "id": "b79f4d8e-4549-4da4-9a9c-a9d13452c7d6",
    "in_using": true,
    "name": "aa",
    "project_id": "ed202955e111444e8ced21a1bd75fc59",
    "success_messages": 0,
    "target": {
      "created_at": "2022-06-02T11:15:26.29972+08:00",
      "description": "",
      "id": "591ba510-8c62-41b8-a0c3-d94262ef97ef",
      "ief_instance_id": "38898a99-d67c-41f8-a8cb-8c53d6d297ba",
      "is_shared": false,
      "name": "apigw",
      "project_id": "ed202955e111444e8ced21a1bd75fc59",
      "properties": {
        "domain_id": "d0857ebddc514a7381c3673363e61337"
      },
      "type": "apigw",
      "updated_at": "2022-06-02T11:15:26.29972+08:00"
    },
    "target_resource": {
      "resource": "https://www.fake.com"
    },
    "updated_at": "2022-11-02T07:17:01.372735998Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
