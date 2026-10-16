# ListComputingCluster

获取计算集群列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/computing-clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
```

## 请求示例

```bash
hcloud eiHealth ListComputingCluster/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clusters.[N].id
    string    已绑定的集群ID。
  clusters.[N].name
    string    计算集群名称。
  clusters.[N].version
    string    计算集群版本。
  clusters.[N].flavor
    string    计算集群规格。
  clusters.[N].category
    string    计算集群类别。CCE代表CCE集群，Turbo代表CCE Turbo集群。
  clusters.[N].status
    string    计算集群绑定状态，支持RUNNING|INSTALL_FAILED|UNINSTALL_FAILED|INSTALLING|UNINSTALLING。
  clusters.[N].active_nodes_number
    integer    计算集群可用节点数。
  clusters.[N].total_nodes_number
    integer    计算集群总节点数。
  clusters.[N].create_time
    string    计算集群绑定时间。
  clusters.[N].cce_create_time
    string    cce集群创建时间。
  clusters.[N].cce_status
    string    cce集群绑态。
  clusters.[N].cce_id
    string    cce集群ID。
  clusters.[N].billing_mode
    string    计费模式，prepaid表示包周期，postpaid表示按需。
  count
    integer    计算集群总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusters": [
    {
      "active_nodes_number": 1,
      "category": "CCE",
      "cce_id": "afdccb56-5bb6-11eb-8a0d-fa163e3dddwa",
      "cce_status": "Available",
      "create_time": "2024-01-01T14:25:50Z",
      "flavor": "cce.s1.small",
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "name": "cce_cluster_name",
      "status": "Running",
      "total_nodes_number": 1,
      "version": 1.25
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
