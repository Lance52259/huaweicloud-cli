# ListClusterEventLogs

查询k8s集群事件列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/cluster/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    query    集群id
  --end_time
    required    integer    query    查询日志范围的最大时间
  --limit
    required    integer    query    每页显示个数，默认为10
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --start_time
    required    integer    query    查询日志范围的最小时间
  --cluster_name
    optional    string    query    集群名称
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --event_name
    optional    string    query    事件名称
  --event_type
    optional    string    query    事件类型，包含以下几种：
    - Warning：警告事件
    - Normal：普通事件
  --line_num
    optional    string    query    查询cce集群事件时需要传的分页行号
  --namespace
    optional    string    query    产生事件的命名空间
  --reason
    optional    string    query    事件的触发原因
  --resource_name
    optional    string    query    产生事件的资源名称
  --resource_type
    optional    string    query    产生事件的资源类型
```

## 请求示例

1. 执行 `hcloud HSS ListClusterEventLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListClusterEventLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cluster_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "event_name": "value",
    "event_type": "value",
    "limit": 1,
    "line_num": "value",
    "namespace": "value",
    "offset": 1,
    "reason": "value",
    "resource_name": "value",
    "resource_type": "value",
    "start_time": 1
  }
}
```

```bash
hcloud HSS ListClusterEventLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    日志总条数
  data_list.[N].cluster_name
    string    集群名称
  data_list.[N].cluster_id
    string    集群id
  data_list.[N].cluster_type
    string    集群类型，包含以下几种：
    - cce：cce集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
  data_list.[N].time
    integer    日志产生的时间
  data_list.[N].namespace
    string    触发事件的命名空间
  data_list.[N].event_name
    string    事件名称
  data_list.[N].event_type
    string    事件类型
  data_list.[N].resource_type
    string    资源类型
  data_list.[N].resource_name
    string    资源名称
  data_list.[N].reason
    string    事件触发的原因
  data_list.[N].line_num
    string    cce集群事件的行号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "b075094b-d21a-499a-9006-624089c94402",
      "cluster_name": "ywk-55555",
      "cluster_type": "cce",
      "event_name": "kube-flannel-ds-5qrl6.182493b545b889d7",
      "event_type": "Normal",
      "line_num": "12345",
      "namespace": "kube-flannel",
      "reason": "Pulling image \"ghcr.io/flannel-io/flannel-cni-plugin:v1.6.2-flannel1\"",
      "resource_name": "kube-flannel-ds-5qrl6",
      "resource_type": "imagetag",
      "time": 1814080859608
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
