# ListWorkLoads

查询集群下某一命名空间下的工作负载。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container-network/{{cluster_id}}/{{namespace}}/workloads`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群id
  --namespace
    required    string    path    命名空间
  --workload_type
    required    string    query    工作负载类型，包含如下：
      - deployments：无状态负载
      - statefulsets：有状态负载
      - daemonsets：守护进程表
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

1. 执行 `hcloud HSS ListWorkLoads --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWorkLoads --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "namespace": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "workload_type": "value"
  }
}
```

```bash
hcloud HSS ListWorkLoads --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].workload_id
    string    工作负载ID
  [N].workload_name
    string    工作负载名称
  [N].workload_type
    string    工作负载类型，包含如下：
      - deployments：无状态负载
      - statefulsets：有状态负载
      - daemonsets：守护进程表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "workload_id": "3d30ed8a-5534-4b41-9977-dbd83aa22b34",
    "workload_name": "nginx",
    "workload_type": "deployments"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
