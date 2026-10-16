# ListClusterAuditLogs

查询k8s集群审计日志列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/cluster/audit-logs`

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
  --host_id
    optional    string    query    主机id
  --host_ip
    optional    string    query    主机ip
  --host_name
    optional    string    query    主机名称
  --line_num
    optional    string    query    查询cce集群日志时需要传的分页行号
  --verb
    optional    string    query    审计日志对应的动作，包含以下几种：
    - create：创建资源
    - delete：删除资源
    - deletecollection：批量删除资源集合
    - patch：修改资源
    - update：更新资源
    - get：获取资源
    - list：获取资源列表
    - watch：监控资源
```

## 请求示例

1. 执行 `hcloud HSS ListClusterAuditLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListClusterAuditLogs --skeleton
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
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "line_num": "value",
    "offset": 1,
    "start_time": 1,
    "verb": "value"
  }
}
```

```bash
hcloud HSS ListClusterAuditLogs --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].time
    integer    日志产生的时间
  data_list.[N].content
    string    审计日志的内容，json格式的字符串
  data_list.[N].cluster_type
    string    集群类型，包含以下几种：
    - cce：cce集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
  data_list.[N].host_id
    string    主机ID
  data_list.[N].host_name
    string    主机名称
  data_list.[N].host_ip
    string    主机ip
  data_list.[N].line_num
    string    cce集群日志的行号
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
      "content": "{\"method\":\"GET\",\"url\":\"/v2/manage/namespaces/cdcssd-2/repos/log4j/tags\",\"reason\":\"listImageTagscdcssd-2/log4j:*\"}",
      "host_id": "16***0dc-94cb-4ca3-9087-06***cd168c1",
      "host_ip": "192.168.0.93",
      "host_name": "111",
      "time": 1814080859608
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
