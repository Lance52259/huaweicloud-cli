# InstalledInstanceAgentList

实例安装Agent列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/serverless/install/install-agent`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --type
    required    string    query    **参数解释**：
    接入后展示维度
    **约束限制**：
    不涉及
    **取值范围**：
    - workload：工作负载。
    - cluster：集群。
    
    **默认取值**：
    cluster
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
  --workload_id
    optional    string    query    **参数解释**：
    工作负载ID，type为cluster时传参为集群ID，展示该集群下工作负载详情；type为workload时传参为工作负载ID，展示该工作负载详情；不传参时，展示type类型所有详情。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS InstalledInstanceAgentList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS InstalledInstanceAgentList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "type": "value",
    "workload_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS InstalledInstanceAgentList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    安装列表总数
    **取值范围**:
    最小值0，最大值2147483647
  access_error_num
    integer    **参数解释**:
    安装列表接入异常工作负载/集群个数
    **取值范围**:
    最小值0，最大值2147483647
  run_error_num
    integer    **参数解释**:
    安装列表运行异常工作负载/集群个数
    **取值范围**:
    最小值0，最大值2147483647
  upgrade_num
    integer    **参数解释**:
    安装列表待升级Agent数
    **取值范围**:
    最小值0，最大值2147483647
  upgrade_failed_num
    integer    **参数解释**:
    安装列表升级失败实例数
    **取值范围**:
    最小值0，最大值2147483647
  cluster_list.[N].enterprise_project_name
    string    **参数解释**:
    所属企业项目名称
    **取值范围**:
    字符长度0-65535位
  cluster_list.[N].cluster_version
    string    **参数解释**:
    集群版本
    **取值范围**:
    字符长度0-256位
  cluster_list.[N].cluster_id
    string    **参数解释**:
    集群id
    **取值范围**:
    字符长度0-64位
  cluster_list.[N].cluster_name
    string    **参数解释**:
    所属集群
    **取值范围**:
    字符长度0-256位
  cluster_list.[N].cluster_status
    string    **参数解释**：
    集群状态，从CCE同步状态
    **取值范围**：
    - workload：工作负载。
    - cluster：集群。
  cluster_list.[N].installed_pod_num
    integer    **参数解释**:
    已安装实例个数
    **取值范围**:
    最小值0，最大值2147483647
  cluster_list.[N].pod_num
    integer    **参数解释**:
    全部实例个数
    **取值范围**:
    最小值0，最大值2147483647
  cluster_list.[N].protect_pod_num
    integer    **参数解释**:
    已防护实例数
    **取值范围**:
    最小值0，最大值2147483647
  cluster_list.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  cluster_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].enterprise_project_name
    string    **参数解释**:
    所属企业项目名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].workload_name
    string    **参数解释**:
    工作负载名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].workload_id
    string    **参数解释**:
    工作负载Id
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].workload_type
    string    **参数解释**:
    工作负载类型
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].workload_status
    string    **参数解释**:
    工作负载状态
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].namespace_name
    string    **参数解释**:
    命名空间名称
    **取值范围**:
    字符长度0-256位
  workload_list.[N].cluster_name
    string    **参数解释**:
    所属集群名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].cluster_id
    string    **参数解释**:
    所属集群ID
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].agent_version
    string    **参数解释**:
    agent版本
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].installed_pod_num
    integer    **参数解释**:
    已安装实例个数
    **取值范围**:
    最小值0，最大值2147483647
  workload_list.[N].not_install_num
    integer    **参数解释**:
    未安装实例个数
    **取值范围**:
    最小值0，最大值2147483647
  workload_list.[N].install_failed_num
    integer    **参数解释**:
    安装失败实例个数
    **取值范围**:
    最小值0，最大值2147483647
  workload_list.[N].offline_num
    integer    **参数解释**:
    离线agent个数
    **取值范围**:
    最小值0，最大值2147483647
  workload_list.[N].pod_num
    integer    **参数解释**:
    全部实例个数
    **取值范围**:
    最小值0，最大值2147483647
  workload_list.[N].protect_pod_num
    integer    **参数解释**:
    已防护实例个数
    **取值范围**:
    最小值0，最大值2147483647
  workload_list.[N].running_job_num
    integer    **参数解释**:
    运行任务数
    **取值范围**:
    最小值0，最大值2147483647
  workload_list.[N].image_name.[N]
    array<string>    镜像名称
  workload_list.[N].labels.[N].key
    string    标签名称
  workload_list.[N].labels.[N].val
    string    标签值
  workload_list.[N].instance_info.[N].enterprise_project_name
    string    **参数解释**:
    所属企业项目名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].instance_name
    string    **参数解释**:
    实例名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].instance_id
    string    **参数解释**:
    实例ID
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].instance_ip
    string    **参数解释**:
    实例IP
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].instance_status
    string    **参数解释**:
    实例状态
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].namespace_name
    string    **参数解释**:
    命名空间名称
    **取值范围**:
    字符长度0-256位
  workload_list.[N].instance_info.[N].agent_status
    string    **参数解释**:
    agent状态
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].agent_id
    string    **参数解释**:
    agentID标识
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].instance_info.[N].subscribe_time
    integer    **参数解释**:
    开通防护时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].instance_info.[N].cpu_request
    string    **参数解释**:
    cpu申请值
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].cpu_limit
    string    **参数解释**:
    cpu限制值
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].policy_group_name
    string    **参数解释**:
    策略组名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].labels.[N].key
    string    标签名称
  workload_list.[N].instance_info.[N].labels.[N].val
    string    标签值
  workload_list.[N].instance_info.[N].cluster_name
    string    **参数解释**:
    所属集群名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].workload_name
    string    **参数解释**:
    所属工作负载名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].cluster_id
    string    **参数解释**:
    所属集群ID
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].container_info.[N].container_name
    string    **参数解释**:
    容器名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].container_info.[N].container_status
    string    **参数解释**:
    容器状态
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].container_info.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].container_info.[N].cpu_limit
    string    **参数解释**:
    cpu限制值
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].container_info.[N].memory_limit
    string    **参数解释**:
    内存限制值
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].container_info.[N].restart_count
    string    **参数解释**:
    重启次数
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].container_info.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].instance_info.[N].is_support_protect
    boolean    **参数解释**:
    实例是否支持开关防护
    **取值范围**:
    - true：是。
    - false：否。
  workload_list.[N].instance_info.[N].reason
    string    **参数解释**:
    实例不支持开关防护的原因
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].instance_info.[N].vul_num
    integer    **参数解释**:
    实例漏洞风险数
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].instance_info.[N].app_vul_num
    integer    **参数解释**:
    实例应用漏洞风险数
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].instance_info.[N].linux_vul_num
    integer    **参数解释**:
    实例系统漏洞风险数
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].instance_info.[N].security_num
    integer    **参数解释**:
    实例基线检查数
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].instance_info.[N].event_num
    integer    **参数解释**:
    实例入侵风险数
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].last_schedule_time
    integer    **参数解释**:
    普通任务为完成时间，定时任务类型为最近调度时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  workload_list.[N].schedule
    string    **参数解释**:
    定时任务类型 任务触发
    **取值范围**:
    字符长度0-65535位
  workload_list.[N].upgradable
    boolean    **参数解释**:
    是否可升级
    **取值范围**:
    - true：是。
    - false：否。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_error_num": 0,
  "run_error_num": 0,
  "total_num": 1,
  "upgrade_failed_num": 0,
  "upgrade_num": 0,
  "workload_list": [
    {
      "agent_version": "2.2.0",
      "cluster_id": "0f6d2f6e-2c37-4a5d-b2f1-9a09c1e2d3e4",
      "cluster_name": "cce-test",
      "create_time": 1743523207894,
      "enterprise_project_name": "所有项目",
      "image_name": [
        "nginx:latest"
      ],
      "install_failed_num": 0,
      "installed_pod_num": 1,
      "labels": [],
      "last_schedule_time": 1743523207894,
      "namespace_name": "default",
      "not_install_num": 0,
      "offline_num": 0,
      "pod_num": 1,
      "protect_pod_num": 1,
      "protect_status": "protecting",
      "running_job_num": 0,
      "schedule": "",
      "upgradable": false,
      "workload_id": "eab583a8-ff16-4b7a-aefc-e95ad3a78388",
      "workload_name": "nginx",
      "workload_status": "running",
      "workload_type": "deployment"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
