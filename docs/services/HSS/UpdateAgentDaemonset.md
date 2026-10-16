# UpdateAgentDaemonset

更新集群daemonset。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/container/kubernetes/clusters/{{cluster_id}}/daemonsets`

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
  --agent_version
    optional    string    body    agent版本
  --auto_upgrade
    optional    boolean    body    开启agent自动升级
  --cce_protection_type
    optional    string    body    cce防护类型，cce集成防护调用场景使用:
      - cluster_level:集群级别防护
      - node_level:节点级别防护
  --charging_mode
    optional    string    body    付费模式，cce集成防护调用场景使用:
      - on_demand:按需
      - free_security_check:免费安全体检
  --cluster_name
    optional    string    body    集群名称
  --invoked_service
    optional    string    body    调用服务，默认hss，cce集成防护调用场景使用:
      - hss：hss服务
      - cce：cce服务
  --prefer_packet_cycle
    optional    boolean    body    优先使用包周期配额，cce集成防护调用场景使用，默认false
  --resource_info.cpu_limit
    optional    string    body    **参数解释**:
    cpu最大值
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-32位
    **默认取值**:
    不涉及
  --resource_info.mem_limit
    optional    string    body    **参数解释**:
    内存最大值
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-32位
    **默认取值**:
    不涉及
  --resource_info.mode
    optional    string    body    **参数解释**：
    资源限制类型：默认规则or自定义or自适应
    **约束限制**：
    不涉及
    **取值范围**：
    - default：默认类型。
    - customized：用户自定义类型。
    - adaptive：自适应类型。
    
    **默认取值**：
    不涉及
  --runtime_info.[N].runtime_name
    optional    string    body    运行时名称：
      - crio_endpoint：CRIO
      - containerd_endpoint：Containerd
      - docker_endpoint：Docker
      - isulad_endpoint：Isulad
      - podman_endpoint：Podman
  --runtime_info.[N].runtime_path
    optional    string    body    运行时路径
  --schedule_info.node_selector.[N]
    optional    array<string>    body    节点选择器
  --schedule_info.pod_tolerances.[N]
    optional    array<string>    body    pod容忍度
```

## 请求示例

1. 执行 `hcloud HSS UpdateAgentDaemonset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateAgentDaemonset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_version": "value",
    "auto_upgrade": true,
    "cce_protection_type": "value",
    "charging_mode": "value",
    "cluster_name": "value",
    "invoked_service": "value",
    "prefer_packet_cycle": true,
    "resource_info": {
      "cpu_limit": "value",
      "mem_limit": "value",
      "mode": "value"
    },
    "runtime_info": [
      {
        "runtime_name": "value",
        "runtime_path": "value"
      }
    ],
    "schedule_info": {
      "node_selector": [
        {}
      ],
      "pod_tolerances": [
        {}
      ]
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateAgentDaemonset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
