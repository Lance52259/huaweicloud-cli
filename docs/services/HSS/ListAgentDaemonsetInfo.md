# ListAgentDaemonsetInfo

获取集群daemonset列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/clusters/daemonsets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --access_status
    optional    boolean    query    **参数解释**：
    按照集群的接入状态进行查询，true为已接入，false为未接入
    **约束限制**：
    不涉及
    **取值范围**：
    - true：已接入。
    - false：未接入。
    
    **默认取值**：
    不涉及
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
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --show_cluster_log_status
    optional    boolean    query    **参数解释**：
    查询结果是否显示集群日志的接入状态
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**：
    false
  --type
    optional    string    query    **参数解释**：
    集群类型
    **约束限制**：
    不涉及
    **取值范围**：
    - cce：CCE集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAgentDaemonsetInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAgentDaemonsetInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "access_status": true,
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "show_cluster_log_status": true,
    "type": "value"
  }
}
```

```bash
hcloud HSS ListAgentDaemonsetInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].latest_version
    boolean    **参数解释**
    是否最新版本
    **取值范围**
    - true：是。
    - false：否。
  data_list.[N].agent_version
    string    **参数解释**
    集群agent版本
    **取值范围**
    字符长度0-32位
  data_list.[N].cluster_name
    string    **参数解释**
    集群名称
    **取值范围**
    字符长度0-256位
  data_list.[N].cluster_id
    string    **参数解释**
    集群id
    **取值范围**
    字符长度1-256位
  data_list.[N].namespace
    string    **参数解释**
    命名空间
    **取值范围**
    字符长度1-32位
  data_list.[N].cluster_type
    string    **参数解释**
    集群类型
    **取值范围**
    字符长度1-32位
  data_list.[N].node_num
    integer    **参数解释**
    节点总数
    **取值范围**
    取值0-65535
  data_list.[N].ds_info.desired_num
    integer    **参数解释**
    目标数量
    **取值范围**
    取值0-65535
  data_list.[N].ds_info.current_num
    integer    **参数解释**
    当前数量
    **取值范围**
    取值0-65535
  data_list.[N].ds_info.ready_num
    integer    **参数解释**
    就绪数量
    **取值范围**
    取值0-65535
  data_list.[N].cluster_status
    string    **参数解释**:
    集群状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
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
    - Empty：集群无任何资源。
    
    **默认取值**:
    不涉及
  data_list.[N].installed_status
    string    **参数解释**:
    集群ds安装状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
    - installing：安装中。
    - install_success：安装成功。
    - install_failed：安装失败。
    - partially_success：部分安装成功。
    - upgrade_success：升级成功。
    - upgrade_failed：升级失败。
    - upgrading：升级中。
    - none：未安装。
    
    **默认取值**:
    不涉及
  data_list.[N].access_status
    string    **参数解释**：
    集群anp接入状态
    **约束限制**：
    不涉及
    **取值范围**：
    - not_connect：未连接。
    - connect_success：连接成功。
    - connect_fail：连接失败。
    - connect_disruption：连接中断。
    
    **默认取值**：
    不涉及
  data_list.[N].combined_status
    string    **参数解释**：
    集群anp与ds的组合状态
    **约束限制**：
    不涉及
    **取值范围**：
    - accessing：接入中。
    - access_error：接入异常。
    - running：运行中。
    - run_error：运行异常。
    - upgrading：升级中。
    - upgrade_error：升级失败。
    
    **默认取值**：
    不涉及
  data_list.[N].failed_message
    string    **参数解释**
    集群插件接入失败的原因
    **取值范围**
    字符长度1-256位
  data_list.[N].cluster_log_status
    string    **参数解释**：
    集群日志的接入状态
    **约束限制**：
    不涉及
    **取值范围**：
    - success：接入成功。
    - partial_success：部分接入。
    
    **默认取值**：
    不涉及
  data_list.[N].invoked_service
    string    **参数解释**：
    调用服务，标识cce免费体检报告
    **约束限制**：
    不涉及
    **取值范围**：
    - hss：hss服务。
    - cce：cce服务。
    
    **默认取值**：
    不涉及
  data_list.[N].registry_info.registry_type
    string    **参数解释**
    镜像仓库类型
    **取值范围**
    字符长度1-256位
  data_list.[N].registry_info.registry_addr
    string    **参数解释**
    镜像仓地址
    **取值范围**
    字符长度1-256位
  data_list.[N].registry_info.registry_username
    string    **参数解释**
    镜像仓用户名
    **取值范围**
    字符长度1-256位
  data_list.[N].registry_info.namespace
    string    **参数解释**
    组织
    **取值范围**
    字符长度1-256位
  data_list.[N].resource_info.mode
    string    **参数解释**
    资源限制类型：默认规则or自定义or自适应
    **取值范围**
    取值0-32
  data_list.[N].resource_info.cpu_limit
    string    **参数解释**
    cpu最大值
    **取值范围**
    字符长度0-32位
  data_list.[N].resource_info.mem_limit
    string    **参数解释**
    内存最大值
    **取值范围**
    字符长度0-32位
  total_num
    integer    **参数解释**
    已接入集群总数
    **取值范围**
    取值0-65535
  upgradeful_num
    integer    **参数解释**
    待升级集群总数
    **取值范围**
    取值0-65535
  err_running_num
    integer    **参数解释**
    运行异常集群总数
    **取值范围**
    取值0-65535
  err_access_num
    integer    **参数解释**
    接入异常集群总数
    **取值范围**
    取值0-65535
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "access_status": "not_connect",
      "cluster_id": "05677f29-1ab0-4ea0-91a3-a72cb8bae59c",
      "cluster_name": "dfx-master",
      "cluster_status": "Available",
      "cluster_type": "self_built_idc",
      "combined_status": "running",
      "ds_info": {},
      "installed_status": "none",
      "node_num": 0
    },
    {
      "access_status": "connect_success",
      "cluster_id": "3af2ba4f-1c1d-11ef-935c-0255ac100b0f",
      "cluster_name": "cce-hss-jwmtest",
      "cluster_status": "Available",
      "cluster_type": "cce",
      "combined_status": "running",
      "ds_info": {},
      "installed_status": "none",
      "node_num": 2
    }
  ],
  "err_access_num": 1,
  "err_running_num": 0,
  "total_num": 2,
  "upgradeful_num": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
