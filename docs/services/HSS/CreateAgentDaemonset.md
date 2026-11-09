# CreateAgentDaemonset

创建集群daemonset。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container/kubernetes/clusters/{{cluster_id}}/daemonsets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --auto_upgrade
    optional    boolean    body    开启agent自动升级
  --cluster_name
    optional    string    body    集群名称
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

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateAgentDaemonset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateAgentDaemonset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_upgrade": true,
    "cluster_name": "my_cluster_name",
    "resource_info": {
      "cpu_limit": "0.2",
      "mem_limit": "800",
      "mode": "default"
    },
    "runtime_info": [
      {
        "runtime_name": "podman_endpoint",
        "runtime_path": "unix:///var/run/isulad.sock"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS CreateAgentDaemonset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
