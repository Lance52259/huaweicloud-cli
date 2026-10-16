# ListContainerCmdLogs

查询容器内运行的命令列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/cmd-histories`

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
  --cmd
    optional    string    query    运行的命令行
  --container_id
    optional    string    query    容器id
  --container_name
    optional    string    query    产生日志的容器名称
  --end_time
    optional    integer    query    查询日志范围的最大时间
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --host_id
    optional    string    query    产生日志的容器所在主机的id
  --host_ip
    optional    string    query    产生日志的容器所在主机的ip
  --host_name
    optional    string    query    产生日志的容器所在主机的名称
  --path
    optional    string    query    命令行对应的进程路径
  --start_time
    optional    integer    query    查询日志范围的最小时间
```

## 请求示例

1. 执行 `hcloud HSS ListContainerCmdLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListContainerCmdLogs --skeleton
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
    "cmd": "value",
    "container_id": "value",
    "container_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "path": "value",
    "start_time": 1
  }
}
```

```bash
hcloud HSS ListContainerCmdLogs --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].host_id
    string    主机ID
  data_list.[N].host_name
    string    主机名称
  data_list.[N].private_ip
    string    容器所在主机的私网ip
  data_list.[N].public_ip
    string    主机ip
  data_list.[N].container_name
    string    产生日志的容器名称
  data_list.[N].container_id
    string    产生日志的容器id
  data_list.[N].cmd
    string    执行的命令
  data_list.[N].path
    string    命令行对应的进程路径
  data_list.[N].process_pid
    integer    命令行对应的进程pid
  data_list.[N].user_name
    string    执行命令的用户
  data_list.[N].group_name
    string    执行命令的用户所属用户组
  data_list.[N].parent_process_pid
    integer    父进程pid
  data_list.[N].parent_path
    string    父进程路径
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "d8980c20-fd83-418a-a9c1-1abe9044ee3a",
      "cluster_name": "cluster_1323",
      "cluster_type": "cce",
      "cmd": "nsenter -t 1 -m -n -i -p -u systemctl is-enabled docker",
      "container_id": "eedf8817-f486-4c4f-a395-b8373ecc7ef4",
      "container_name": "edfry",
      "group_name": "testuser",
      "host_id": "09724867-7b91-482d-9702-daf9113f1b62",
      "host_name": "agentcompile-2",
      "parent_path": "/usr/bin/containerd-shim",
      "parent_process_pid": 542637,
      "path": "/usr/bin/ls",
      "private_ip": "172.16.0.**",
      "process_pid": 12345,
      "public_ip": "100.0.0.1",
      "time": 1736925153481,
      "user_name": "testuser"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
