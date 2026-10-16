# ListTrafficMirrorSessions

查询流量镜像会话列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/traffic-mirror-sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：*enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    - 如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:trafficMirrorSessions:list权限。
    - 如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **参数解释**：流量镜像会话ID。
    支持多值查询，查询条件格式：id=xxx&id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --listener_id
    optional    array<string>    query    **参数解释**：流量镜像会话的源监听器ID。
    支持多值查询，查询条件格式：listener_id=xxx&listener_id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer_id
    optional    array<string>    query    **参数解释**：负载均衡器ID。
    支持多值查询，查询条件格式：loadbalancer_id=xxx&loadbalancer_id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向查询。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。
    
    **取值范围**：
    - true：查询上一页。
    - false：查询下一页。
    
    **默认取值**：false
  --traffic_mirror_enable
    optional    boolean    query    **参数解释**：流量镜像功能开关，查询条件格式：traffic_mirror_enable=true或traffic_mirror_enable=false。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_target_id
    optional    array<string>    query    **参数解释**：流量镜像会话的目的ID。
    支持多值查询，查询条件格式：traffic_mirror_target_id=xxx&traffic_mirror_target_id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_target_type
    optional    array<string>    query    **参数解释**：流量镜像会话的目的类型，支持传入elb,eni。
    支持多值查询，查询条件格式：traffic_mirror_target_type=xxx&traffic_mirror_target_type=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListTrafficMirrorSessions/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListTrafficMirrorSessions/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "listener_id": [
      "value1"
    ],
    "loadbalancer_id": [
      "value1"
    ],
    "marker": "value",
    "page_reverse": true,
    "traffic_mirror_enable": true,
    "traffic_mirror_target_id": [
      "value1"
    ],
    "traffic_mirror_target_type": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListTrafficMirrorSessions/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  traffic_mirror_sessions.[N].id
    string    **参数解释**：流量镜像会话ID。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].listener_id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].traffic_mirror_target_id
    string    **参数解释**：镜像会话转发到的目的ID。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].traffic_mirror_target_type
    string    **参数解释**：镜像会话转发的目的类型，支持elb,eni。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].name
    string    **参数解释**：流量镜像会话名称。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].description
    string    **参数解释**：描述信息。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].project_id
    string    **参数解释**：项目ID。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].traffic_mirror_enable
    boolean    **参数解释**：流量镜像会话功能开关。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].virtual_network_id
    integer    **参数解释**：指定VNI，用于区分不同会话的镜像流量。
    
    **取值范围**：不涉及
  traffic_mirror_sessions.[N].packet_length
    integer    **参数解释**：最大传输单元MTU。
    
    **取值范围**：不涉及
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "281e8768-94f9-45e9-9f3d-9fe2a122ad67",
    "previous_marker": "281e8768-94f9-45e9-9f3d-9fe2a122ad67"
  },
  "request_id": "5b43d31cd5217ffca57c2c4177e1b1ee",
  "traffic_mirror_sessions": [
    {
      "created_at": "2024-06-07T08:52:38Z",
      "description": null,
      "id": "c65cd33f-0095-4eb3-8959-43537ed6fab4",
      "listener_id": "90a0a129-7c0c-498a-b894-2f481577f03d",
      "name": "asd",
      "packet_length": 96,
      "project_id": "86f9bb15ce80442680229fcd4dc96582",
      "traffic_mirror_enable": true,
      "traffic_mirror_target_id": "ef513b1d-a6ba-4139-b8b4-c2f94adcc534",
      "traffic_mirror_target_type": "eni",
      "updated_at": "2024-06-07T08:52:38Z",
      "virtual_network_id": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
