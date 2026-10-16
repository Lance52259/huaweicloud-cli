# ListKubernetesClusterDetails

查询容器Kubernetes集群列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_name
    optional    string    query    集群名称
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --load_agent_info
    optional    boolean    query    是否加载agent相关信息，默认false
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --scene
    optional    string    query    查询场景类型，包含如下：
      -cluster_risk : 集群风险场景
```

## 请求示例

1. 执行 `hcloud HSS ListKubernetesClusterDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListKubernetesClusterDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "load_agent_info": true,
    "offset": 1,
    "scene": "value"
  }
}
```

```bash
hcloud HSS ListKubernetesClusterDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  last_update_time
    integer    最近更新时间
  total_num
    integer    集群总数
  cluster_info_list.[N].id
    string    id
  cluster_info_list.[N].cluster_name
    string    集群名称
  cluster_info_list.[N].cluster_id
    string    集群ID
  cluster_info_list.[N].cluster_type
    string    **参数解释**:
    集群类型
    **约束限制**:
    不涉及
    **取值范围**:
    - k8s：原生集群
    - cce：CCE集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
    
    **默认取值**:
    不涉及
  cluster_info_list.[N].status
    string    **参数解释**:
    集群状态(11种)
    **约束限制**:
    不涉及
    **取值范围**:
      - Available：可用，表示集群处于正常状态。
      - Unavailable：不可用，表示集群异常，需手动删除或联系管理员删除。
      - ScalingUp：扩容中，表示集群正处于扩容过程中。
      - ScalingDown：缩容中，表示集群正处于缩容过程中。
      - Creating：创建中，表示集群正处于创建过程中。
      - Deleting：删除中，表示集群正处于删除过程中。
      - Upgrading：升级中，表示集群正处于升级过程中。
      - Resizing：规格变更中，表示集群正处于变更规格中。
      - RollingBack：回滚中，表示集群正处于回滚过程中。
      - RollbackFailed：回滚异常，表示集群回滚异常，需联系管理员进行回滚重试。
      - Empty：集群无任何资源
    
    **默认取值**:
    不涉及
  cluster_info_list.[N].version
    string    集群版本
  cluster_info_list.[N].total_nodes_number
    integer    节点总数
  cluster_info_list.[N].active_nodes_number
    integer    正常节点数
  cluster_info_list.[N].creation_timestamp
    integer    创建时间戳
  cluster_info_list.[N].agent_installed_num
    integer    集群下已安装agent节点数
  cluster_info_list.[N].agent_install_failed_num
    integer    集群下安装失败节点数
  cluster_info_list.[N].agent_not_install_num
    integer    集群下未安装agent节点数
  cluster_info_list.[N].agent_ds_install_status
    string    集群下agent-ds安装状态，关联agent相关信息时则需同时考虑last_operate_time时间，包含如下2种。
      - NotInstall：未状态。
      - Installed：已安装。
  cluster_info_list.[N].agent_ds_failed_reason
    string    操作失败原因
  cluster_info_list.[N].last_operate_timestamp
    integer    最近操作时间戳，daemonset脚本安装操作时间，间隔10分钟以内时，agent仍处于安装中
  cluster_info_list.[N].last_scan_time
    integer    集群最近一次扫描时间戳
  cluster_info_list.[N].sys_vul_num
    integer    集群下系统漏洞个数
  cluster_info_list.[N].app_vul_num
    integer    集群下应用漏洞个数
  cluster_info_list.[N].emg_vul_num
    integer    集群下应急漏洞个数
  cluster_info_list.[N].risk_assess_num
    integer    集群下风险评估问题个数
  cluster_info_list.[N].sec_comp_num
    integer    集群下安全合规问题个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_info_list": [
    {
      "active_nodes_number": 0,
      "cluster_id": "1aee3ca1-69f0-4390-a7e5-adcf90e4728f",
      "cluster_name": "yescrypt",
      "cluster_type": "self_built_hw",
      "creation_timestamp": 1743575464217,
      "id": "1aee3ca1-69f0-4390-a7e5-adcf90e4728f",
      "status": "Available",
      "total_nodes_number": 0
    }
  ],
  "last_update_time": 1744311874662,
  "total_num": 21
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
