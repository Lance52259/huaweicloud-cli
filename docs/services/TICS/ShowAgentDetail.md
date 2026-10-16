# ShowAgentDetail

功能描述：用户可以使用该接口获取单个可信计算节点详情信息。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/agents/{{agent_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_id
    required    string    path    可信节点ID
```

## 请求示例

```bash
hcloud TICS ShowAgentDetail --cli-profile=profileName --project_id=value --agent_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_deploy": {
    "agent_id": "22a38e92ef7e4284b666b2a14bc29462",
    "agent_name": "agent_7819",
    "aom_flag": true,
    "bcs_flag": false,
    "cce_version": "v1.19.10",
    "create_time": "2022-10-08T08:54:26.000+00:00",
    "creator_domain_id": "098593b06a80d2a30f5fc004c28f6da0",
    "creator_id": "098593b08f00d2a34f64c004408b64bc",
    "creator_name": "user01",
    "creator_project_id": "098593b07680d2a32f62c004a482da10",
    "deploy_status": "RUNNING",
    "deploy_type": "CCE",
    "deployment_event_information": "Closing agent container",
    "high_avail": false,
    "image_id": "115",
    "image_version": "1.15.1",
    "league_id": "ef73b252a0ad4b5db21a12c40a413b2f",
    "league_name": "test",
    "league_region_name": "cn-north-4",
    "league_version": "1.15.1",
    "nat_id": "baedab5b-d120-43a6-b965-5b3d7e2deae5",
    "storage_mount_type": "OBS"
  },
  "agent_deploy_bcs": null,
  "agent_deploy_detail": {
    "agent_id": "22a38e92ef7e4284b666b2a14bc29462",
    "cce_cluster_id": "233ac994-46e7-11ed-9162-0255ac100b09",
    "cce_cluster_name": "tics-agent-22a38e92ef7e4284b666b2a14bc29462",
    "console_ip": "100.85.116.131",
    "console_port": 30912,
    "namespace_name": "default",
    "obs_pvc_name": "cce-obs-22a38e92ef7e4284b666b2a14bc29462",
    "persistence_id": "pvc-747d6aa1-22cc-4993-a32e-1c6c64f38bdb",
    "resource_spec_code": "agent.middle",
    "web_port": 30964
  },
  "agent_deploy_nat": {
    "nat_id": "baedab5b-d120-43a6-b965-5b3d7e2deae5",
    "project_id": "098593b07680d2a32f62c004a482da10",
    "subnet_id": "9cc4bdd1-ad35-4d0f-849c-71d305121f61",
    "vpc_id": "670ad039-5188-4c18-9ca2-a6b29bd18d67"
  },
  "agent_deploy_node": {
    "agent_id": "22a38e92ef7e4284b666b2a14bc29462",
    "ecs_server_id": "5461246e-29fc-4016-b422-4b0db86a89a6",
    "nat_eip": "100.85.116.131",
    "nat_eip_id": "1966fa41-229e-4595-a725-e99266ce9587",
    "node_az": "cn-north-7c",
    "node_id": "8e204053-46e8-11ed-9162-0255ac100b09",
    "node_ip": "192.168.0.208",
    "node_name": "node-22a38e92ef7e4284b666b2a14bc29462-0"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
