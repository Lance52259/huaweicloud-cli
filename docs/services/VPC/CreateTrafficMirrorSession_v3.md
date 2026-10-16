# CreateTrafficMirrorSession

创建流量镜像会话

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/traffic-mirror-sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --traffic_mirror_session.name
    required    string    body    功能说明：流量镜像会话名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --traffic_mirror_session.priority
    required    integer    body    功能说明：会话优先级
    取值范围：1~32766
  --traffic_mirror_session.traffic_mirror_filter_id
    required    string    body    功能说明：流量镜像筛选条件ID
  --traffic_mirror_session.traffic_mirror_sources.[N]
    required    array<string>    body    功能说明：镜像源ID列表，支持弹性网卡作为镜像源。
    约束：一个镜像会话默认最大支持10个镜像源。
  --traffic_mirror_session.traffic_mirror_target_id
    required    string    body    功能说明：镜像目的ID
  --traffic_mirror_session.traffic_mirror_target_type
    required    string    body    功能说明：镜像目的类型
    取值范围：
        eni：弹性网卡
        elb：私网弹性负载均衡
  --traffic_mirror_session.description
    optional    string    body    功能说明：流量镜像会话的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --traffic_mirror_session.enabled
    optional    string    body    功能说明：是否开启会话
    取值范围：true、false
    默认值：false
  --traffic_mirror_session.packet_length
    optional    string    body    功能说明：最大传输单元MTU
    取值范围：1~1460
    默认值：96
  --traffic_mirror_session.type
    optional    string    body    功能说明：支持的镜像源类型
    取值范围：
        eni：弹性网卡
  --traffic_mirror_session.virtual_network_id
    optional    string    body    功能说明：指定VNI，用于区分不同会话的镜像流量
    取值范围：0~16777215
    默认值：1
```

## 请求示例

1. 执行 `hcloud VPC CreateTrafficMirrorSession/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateTrafficMirrorSession/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "traffic_mirror_session": {
      "description": "value",
      "enabled": "value",
      "name": "value",
      "packet_length": "value",
      "priority": 1,
      "traffic_mirror_filter_id": "value",
      "traffic_mirror_sources": [
        {}
      ],
      "traffic_mirror_target_id": "value",
      "traffic_mirror_target_type": "value",
      "type": "value",
      "virtual_network_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreateTrafficMirrorSession/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  traffic_mirror_session.id
    string    功能说明：流量镜像会话ID
  traffic_mirror_session.project_id
    string    功能说明：项目ID
  traffic_mirror_session.name
    string    功能说明：流量镜像会话名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  traffic_mirror_session.description
    string    功能说明：流量镜像会话的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_session.traffic_mirror_filter_id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_session.traffic_mirror_sources.[N]
    array<string>    功能说明：镜像源ID列表，支持弹性网卡作为镜像源。
    约束：一个镜像会话默认最大支持10个镜像源。
  traffic_mirror_session.traffic_mirror_target_id
    string    功能说明：镜像目的ID
  traffic_mirror_session.traffic_mirror_target_type
    string    功能说明：镜像目的类型
    取值范围：
        eni：弹性网卡
        elb：私网弹性负载均衡
  traffic_mirror_session.virtual_network_id
    integer    功能说明：指定VNI，用于区分不同会话的镜像流量
    取值范围：0~16777215
    默认值：1
  traffic_mirror_session.packet_length
    integer    功能说明：最大传输单元MTU
    取值范围：1~1460
    默认值：96
  traffic_mirror_session.priority
    integer    功能说明：会话优先级
    取值范围：1~32766
  traffic_mirror_session.enabled
    boolean    功能说明：是否开启会话
    取值范围：true、false
    默认值：false
  traffic_mirror_session.type
    string    功能说明：支持的镜像源类型
    取值范围：
        eni：弹性网卡
  traffic_mirror_session.created_at
    string    功能说明：创建时间戳
  traffic_mirror_session.updated_at
    string    功能说明：更新时间戳
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "9a880225-1d2f-461e-8d8e-1866bfda77db",
  "traffic_mirror_session": {
    "created_at": "2023-03-23T10:53:12Z",
    "description": "",
    "enabled": true,
    "id": "16538eda-7e94-4b90-b5f3-a653f62dc817",
    "name": "test-session",
    "packet_length": 96,
    "priority": 11,
    "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
    "traffic_mirror_filter_id": "b765ba87-c0b4-4f1a-9ec3-d5b1d1ddb137",
    "traffic_mirror_sources": [
      "6134900d-31a6-4b71-8453-dbca7f26982a"
    ],
    "traffic_mirror_target_id": "c9f8acef-d550-4fbe-be7c-e8bfd3501dc1",
    "traffic_mirror_target_type": "eni",
    "type": "eni",
    "updated_at": "2023-03-23T10:53:12Z",
    "virtual_network_id": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
