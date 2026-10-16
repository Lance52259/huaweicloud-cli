# ShowAgentDaemonsetDeployTemplate

获取部署模板，在安装Daemonset的时候提供选择。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
hcloud HSS ShowAgentDaemonsetDeployTemplate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_default
    boolean    是否默认模板
  runtime_info.[N].runtime_name
    string    运行时名称：
      - crio_endpoint：CRIO
      - containerd_endpoint：Containerd
      - docker_endpoint：Docker
      - isulad_endpoint：Isulad
      - podman_endpoint：Podman
  runtime_info.[N].runtime_path
    string    运行时路径
  schedule_info.node_selector.[N]
    array<string>    节点选择器
  schedule_info.pod_tolerances.[N]
    array<string>    pod容忍度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_default": true,
  "runtime_info": [
    {
      "runtime_name": "crio_endpoint",
      "runtime_path": "/var/run/crio/crio.sock"
    },
    {
      "runtime_name": "containerd_endpoint",
      "runtime_path": "/var/run/containerd/containerd.sock"
    },
    {
      "runtime_name": "docker_endpoint",
      "runtime_path": "/var/run/docker.sock"
    },
    {
      "runtime_name": "podman_endpoint",
      "runtime_path": "/var/run/podman/podman.sock"
    },
    {
      "runtime_name": "isulad_endpoint",
      "runtime_path": "/var/run/isulad.sock"
    }
  ],
  "schedule_info": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
