# ShowAgentDetail

功能描述：用户可以使用该接口获取单个可信计算节点详情信息。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/agents/{{agent_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  agent_deploy.agent_id
    string    可信节点Id
  agent_deploy.agent_name
    string    可信节点名称
  agent_deploy.aom_flag
    boolean    是否开启aom监控
  agent_deploy.bcs_flag
    boolean    是否使用区块链存证
  agent_deploy.cce_version
    string    可信节点使用cce集群的版本
  agent_deploy.create_time
    string    可信节点创建时间
  agent_deploy.creator_domain_id
    string    可信节点创建者的租户Id
  agent_deploy.creator_id
    string    可信节点创建者的Id
  agent_deploy.creator_name
    string    可信节点创建者的名称
  agent_deploy.creator_project_id
    string    创建可信节点所在项目Id
  agent_deploy.deploy_status
    string    可信节点部署状态，ABNORMAL.正常,RESTARTING.重启中,RESTART_FAILED.重启失败，ROLLBACKING.回滚中，STARTING.启动中，DEPLOYING.创建中,DEPLOY_FAILED.创建失败,DEPLOY_SUCCESS.创建成功,RUNNING.运行中,DELETING.删除中,DELETE_FAILED.删除失败,DELETE_SUCCESS.删除成功,UPGRADING.升级中,UPGRADE_FAILED.升级失败,ROLLBACK.回退中,ROLLBACK_FAILED.回退失败,SUCCESS.成功,FAILED.失败,TO_START.待开始,IN_PROGRESS.进行中
  agent_deploy.deploy_type
    string    可信节点部署类型，CCE.云容器集群，IEF.边缘容器
  agent_deploy.deployment_event_information
    string    可信节点部署类型
  agent_deploy.high_avail
    boolean    可信节点是否高可用部署
  agent_deploy.image_id
    string    可信节点部署使用的镜像Id
  agent_deploy.image_version
    string    可信节点部署使用的镜像版本
  agent_deploy.league_id
    string    可信节点所在联盟的Id
  agent_deploy.league_name
    string    可信节点所在联盟的名称
  agent_deploy.league_region_name
    string    可信节点所在联盟的区域
  agent_deploy.league_version
    string    可信节点所在联盟的版本
  agent_deploy.nat_id
    string    可信节点使用的网关的Id
  agent_deploy.storage_mount_type
    string    可信节点使用的存储方式，HOST_PATH.本地存储，OBS.对象云存储，SFS_TURBO.极速文件存储
  agent_deploy_bcs.agent_id
    string    可信节点Id
  agent_deploy_bcs.bcs_ip
    string    区块链ip
  agent_deploy_bcs.block_chain_id
    string    区块链Id
  agent_deploy_bcs.block_chain_name
    string    区块链名称
  agent_deploy_bcs.channel_name
    string    通道名称
  agent_deploy_bcs.org_name
    string    组织名称
  agent_deploy_bcs.org_name_hash
    string    组织名称的hash
  agent_deploy_detail.agent_access_address
    string    可信节点访问地址
  agent_deploy_detail.agent_id
    string    可信节点Id
  agent_deploy_detail.cce_cluster_id
    string    可信节点所在cce集群的Id
  agent_deploy_detail.cce_cluster_name
    string    可信节点所在cce集群的名称
  agent_deploy_detail.console_ip
    string    可信节点所在ip
  agent_deploy_detail.console_port
    integer    可信节点服务端口
  agent_deploy_detail.host_path
    string    主机挂载路径，本地挂载才会有值
  agent_deploy_detail.ief_instance_id
    string    ief白金版实例id, 仅IEF高可用部署有值
  agent_deploy_detail.namespace_name
    string    命名空间名称
  agent_deploy_detail.obs_pvc_name
    string    可信节点CCE部署场景，对象文件存储PVC
  agent_deploy_detail.persistence_id
    string    持久化存储唯一标识
  agent_deploy_detail.resource_spec_code
    string    代理部署规格
  agent_deploy_detail.web_port
    integer    可信节点访问端口
  agent_deploy_nat.nat_id
    string    可信节点绑定的网关id
  agent_deploy_nat.project_id
    string    项目id
  agent_deploy_nat.subnet_id
    string    可信节点绑定的CCE集群所在子网id
  agent_deploy_nat.vpc_id
    string    可信节点绑定的CCE集群所在虚拟私有云id
  agent_deploy_node.agent_id
    string    可信节点Id
  agent_deploy_node.agent_vpcep_eps_id
    string    无eip场景下,agent的eps id
  agent_deploy_node.ecs_server_id
    string    弹性云服务器Id，IEF部署同node_id
  agent_deploy_node.league_server_ip_security_group_rule
    string    入方向安全组规则ID
  agent_deploy_node.league_server_snat_ip
    string    联盟server组件的ip，为server的snatip，设置代理节点的入方向安全组规则
  agent_deploy_node.nat_eip
    string    可信节点绑定的网关的ip，CCE部署时会返回该值
  agent_deploy_node.nat_eip_id
    string    可信节点绑定的网关的ip的Id，CCE部署时会返回该值
  agent_deploy_node.node_az
    string    弹性云服务器所在可用区，CCE部署时会返回该值
  agent_deploy_node.node_id
    string    可信节点部署的虚机id，CCE部署情况返回CCE节点ID。
  agent_deploy_node.node_ip
    string    弹性云服务器的私网ip
  agent_deploy_node.node_name
    string    弹性云服务器的名称
  agent_deploy_node.server_to_agent_vpcep_epi_id
    string    无eip场景下,server访问agent的epi id
  agent_deploy_node.server_to_agent_vpcep_epi_ip
    string    无eip场景下,server访问agent的ip
  agent_deploy_node.snat_rule_id
    string    节点绑定的snat id
```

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
