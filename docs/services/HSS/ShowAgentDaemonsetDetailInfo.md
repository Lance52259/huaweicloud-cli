# ShowAgentDaemonsetDetailInfo

获取集群daemonset信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/clusters/{{cluster_id}}/daemonsets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群id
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
```

## 请求示例

```bash
hcloud HSS ShowAgentDaemonsetDetailInfo --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  yaml_content
    string    原始yaml
  node_num
    integer    节点总数
  runtime_info.[N].runtime_name
    string    运行时名称：
      - crio_endpoint：CRIO
      - containerd_endpoint：Containerd
      - docker_endpoint：Docker
      - isulad_endpoint：Isulad
      - podman_endpoint：Podman
  runtime_info.[N].runtime_path
    string    运行时路径
  cluster_status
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
  ds_info.desired_num
    integer    目标数量
  ds_info.current_num
    integer    当前数量
  ds_info.ready_num
    integer    就绪数量
  installed_status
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
  schedule_info.node_selector.[N]
    array<string>    节点选择器
  schedule_info.pod_tolerances.[N]
    array<string>    pod容忍度
  resource_info.mode
    string    **参数解释**：
    资源限制类型：默认规则or自定义or自适应
    **取值范围**：
    - default：默认类型。
    - customized：用户自定义类型。
    - adaptive：自适应类型。
  resource_info.cpu_limit
    string    **参数解释**:
    cpu最大值
    **取值范围**:
    字符长度0-32位
  resource_info.mem_limit
    string    **参数解释**:
    内存最大值
    **取值范围**:
    字符长度0-32位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_status": "Available",
  "installed_status": "install_success",
  "node_num": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
