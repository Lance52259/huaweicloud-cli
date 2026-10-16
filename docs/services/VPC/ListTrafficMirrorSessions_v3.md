# ListTrafficMirrorSessions

查询流量镜像会话列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/traffic-mirror-sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --created_at
    optional    string    query    使用创建时间戳排序
  --description
    optional    string    query    使用镜像会话描述过滤
  --enabled
    optional    string    query    使用enabled过滤
  --id
    optional    string    query    使用镜像会话ID过滤或排序
  --limit
    optional    integer    query    功能说明：每页返回的个数
    取值范围：0-2000
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    string    query    使用镜像会话名称过滤或排序
  --packet_length
    optional    string    query    使用最大传输单元MTU过滤
  --priority
    optional    string    query    使用镜像会话优先级过滤
  --traffic_mirror_filter_id
    optional    string    query    使用筛选条件ID过滤
  --traffic_mirror_target_id
    optional    string    query    使用镜像目的ID过滤
  --traffic_mirror_target_type
    optional    string    query    使用镜像目的类型过滤
  --type
    optional    string    query    使用镜像源类型过滤
  --updated_at
    optional    string    query    使用更新时间戳排序
  --virtual_network_id
    optional    string    query    使用VNI过滤
```

## 请求示例

1. 执行 `hcloud VPC ListTrafficMirrorSessions/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListTrafficMirrorSessions/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "created_at": "value",
    "description": "value",
    "enabled": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "packet_length": "value",
    "priority": "value",
    "traffic_mirror_filter_id": "value",
    "traffic_mirror_target_id": "value",
    "traffic_mirror_target_type": "value",
    "type": "value",
    "updated_at": "value",
    "virtual_network_id": "value"
  }
}
```

```bash
hcloud VPC ListTrafficMirrorSessions/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  traffic_mirror_sessions.[N].id
    string    功能说明：流量镜像会话ID
  traffic_mirror_sessions.[N].project_id
    string    功能说明：项目ID
  traffic_mirror_sessions.[N].name
    string    功能说明：流量镜像会话名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  traffic_mirror_sessions.[N].description
    string    功能说明：流量镜像会话的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_sessions.[N].traffic_mirror_filter_id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_sessions.[N].traffic_mirror_sources.[N]
    array<string>    功能说明：镜像源ID列表，支持弹性网卡作为镜像源。
    约束：一个镜像会话默认最大支持10个镜像源。
  traffic_mirror_sessions.[N].traffic_mirror_target_id
    string    功能说明：镜像目的ID
  traffic_mirror_sessions.[N].traffic_mirror_target_type
    string    功能说明：镜像目的类型
    取值范围：
        eni：弹性网卡
        elb：私网弹性负载均衡
  traffic_mirror_sessions.[N].virtual_network_id
    integer    功能说明：指定VNI，用于区分不同会话的镜像流量
    取值范围：0~16777215
    默认值：1
  traffic_mirror_sessions.[N].packet_length
    integer    功能说明：最大传输单元MTU
    取值范围：1~1460
    默认值：96
  traffic_mirror_sessions.[N].priority
    integer    功能说明：会话优先级
    取值范围：1~32766
  traffic_mirror_sessions.[N].enabled
    boolean    功能说明：是否开启会话
    取值范围：true、false
    默认值：false
  traffic_mirror_sessions.[N].type
    string    功能说明：支持的镜像源类型
    取值范围：
        eni：弹性网卡
  traffic_mirror_sessions.[N].created_at
    string    功能说明：创建时间戳
  traffic_mirror_sessions.[N].updated_at
    string    功能说明：更新时间戳
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "previous_marker": "6cc12480-5a92-4aed-99fb-07c52cc98961"
  },
  "request_id": "f87354b7-eecd-4b64-87f6-bfd6430e33bd",
  "traffic_mirror_sessions": [
    {
      "created_at": "2023-03-14T08:44:12Z",
      "description": "",
      "enabled": true,
      "id": "6cc12480-5a92-4aed-99fb-07c52cc98961",
      "name": "test-session",
      "packet_length": 96,
      "priority": 9,
      "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
      "traffic_mirror_filter_id": "b765ba87-c0b4-4f1a-9ec3-d5b1d1ddb137",
      "traffic_mirror_sources": [
        "6134900d-31a6-4b71-8453-dbca7f26982a"
      ],
      "traffic_mirror_target_id": "029ab12b-dc38-4228-b146-44975bf55250",
      "traffic_mirror_target_type": "eni",
      "type": "eni",
      "updated_at": "2023-03-14T08:44:12Z",
      "virtual_network_id": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
