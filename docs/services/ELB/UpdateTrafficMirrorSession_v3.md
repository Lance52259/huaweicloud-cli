# UpdateTrafficMirrorSession

更新流量镜像会话。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/elb/traffic-mirror-sessions/{{traffic_mirror_session_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --traffic_mirror_session_id
    required    string    path    **参数解释**：流量镜像会话ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_session.description
    optional    string    body    **参数解释**：描述信息。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_session.name
    optional    string    body    **参数解释**：流量镜像会话名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_session.packet_length
    optional    integer    body    **参数解释**：最大传输单元MTU。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_session.project_id
    optional    string    body    **参数解释**：项目ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_session.traffic_mirror_enable
    optional    boolean    body    **参数解释**：流量镜像会话功能开关。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_session.traffic_mirror_target_id
    optional    string    body    **参数解释**：镜像会话转发到的目的ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_session.traffic_mirror_target_type
    optional    string    body    **参数解释**：镜像会话转发的目的类型，支持elb,eni。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --traffic_mirror_session.virtual_network_id
    optional    integer    body    **参数解释**：指定VNI，用于区分不同会话的镜像流量。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB UpdateTrafficMirrorSession/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpdateTrafficMirrorSession/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "traffic_mirror_session": {
      "description": "value",
      "name": "value",
      "packet_length": 1,
      "project_id": "value",
      "traffic_mirror_enable": true,
      "traffic_mirror_target_id": "value",
      "traffic_mirror_target_type": "value",
      "virtual_network_id": 1
    }
  },
  "path": {
    "project_id": "value",
    "traffic_mirror_session_id": "value"
  }
}
```

```bash
hcloud ELB UpdateTrafficMirrorSession/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  traffic_mirror_session.id
    string    **参数解释**：流量镜像会话ID。
    
    **取值范围**：不涉及
  traffic_mirror_session.listener_id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  traffic_mirror_session.traffic_mirror_target_id
    string    **参数解释**：镜像会话转发到的目的ID。
    
    **取值范围**：不涉及
  traffic_mirror_session.traffic_mirror_target_type
    string    **参数解释**：镜像会话转发的目的类型，支持elb,eni。
    
    **取值范围**：不涉及
  traffic_mirror_session.name
    string    **参数解释**：流量镜像会话名称。
    
    **取值范围**：不涉及
  traffic_mirror_session.description
    string    **参数解释**：描述信息。
    
    **取值范围**：不涉及
  traffic_mirror_session.project_id
    string    **参数解释**：项目ID。
    
    **取值范围**：不涉及
  traffic_mirror_session.traffic_mirror_enable
    boolean    **参数解释**：流量镜像会话功能开关。
    
    **取值范围**：不涉及
  traffic_mirror_session.virtual_network_id
    integer    **参数解释**：指定VNI，用于区分不同会话的镜像流量。
    
    **取值范围**：不涉及
  traffic_mirror_session.packet_length
    integer    **参数解释**：最大传输单元MTU。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "59662f86620f8fc09c908eed060a2f0e",
  "traffic_mirror_session": {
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
