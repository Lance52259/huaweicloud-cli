# ListContainerLogs

查询容器日志列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数，默认为10
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --cluster_id
    optional    string    query    集群id
  --cluster_name
    optional    string    query    集群名称
  --container_id
    optional    string    query    容器id
  --container_name
    optional    string    query    产生日志的容器名称
  --content
    optional    string    query    日志内容
  --end_time
    optional    integer    query    查询日志范围的最大时间
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --host_ip
    optional    string    query    产生日志的容器所在主机的ip
  --line_num
    optional    string    query    查询cce集群容器日志时需要传的分页行号
  --namespace
    optional    string    query    产生日志的容器所属的命名空间
  --pod_id
    optional    string    query    产生日志的容器所属pod的id
  --pod_ip
    optional    string    query    产生日志的容器所属pod的ip
  --pod_name
    optional    string    query    产生日志的容器所属pod的名称
  --start_time
    optional    integer    query    查询日志范围的最小时间
```

## 请求示例

1. 执行 `hcloud HSS ListContainerLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListContainerLogs --skeleton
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
    "container_id": "value",
    "container_name": "value",
    "content": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_ip": "value",
    "limit": 1,
    "line_num": "value",
    "namespace": "value",
    "offset": 1,
    "pod_id": "value",
    "pod_ip": "value",
    "pod_name": "value",
    "start_time": 1
  }
}
```

```bash
hcloud HSS ListContainerLogs --cli-profile=profileName --cli-jsonInput=request.json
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
    string    容器日志所属的命名空间
  data_list.[N].pod_name
    string    产生日志的容器所属pod的名称
  data_list.[N].pod_id
    string    产生日志的容器所属pod的id
  data_list.[N].pod_ip
    string    产生日志的容器所属pod的ip
  data_list.[N].host_ip
    string    产生日志的容器所在的主机ip
  data_list.[N].container_name
    string    产生日志的容器名称
  data_list.[N].container_id
    string    产生日志的容器id
  data_list.[N].content
    string    日志的内容
  data_list.[N].line_num
    string    cce集群容器日志的行号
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
      "container_id": "16***0dc-94cb-4ca3-9087-06***cd168c1",
      "container_name": "k8s_infer-3bb780ef-01b2-45b3-bf0c-fc758d507ce1_infer-39cce5d3-07b2-4794-a69d-fc758d507ce1-gruhs-role-0-5d5hzbq_pool-x-infer-test-04f258c84780d5a52f3bc00dc15aa5e7_1dbafeed-e3bb-4bc6-9eaa-1f9bdb50df26_1",
      "content": "successfully started container k8s_infer-3bb780ef-01b2-45b3-bf0c-fc758d507ce1_infer-39cce5d3-07b2-4794-a69d-fc758d507ce1-gruhs-role-0-5d5hzbq_pool-x-infer-test-04f258c84780d5a52f3bc00dc15aa5e7_1dbafeed-e3bb-4bc6-9eaa-1f9bdb50df26_1",
      "host_ip": "192.168.0.9",
      "line_num": "123123",
      "namespace": "hss",
      "pod_id": "b075094b-d21a-499a-9006-624089c94402",
      "pod_ip": "192.168.0.93",
      "pod_name": "infer-39cce5d3-07b2-4794-a69d-fc758d507ce1-gruhs-role-0-5d5hzbq",
      "time": 1814080859608
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
