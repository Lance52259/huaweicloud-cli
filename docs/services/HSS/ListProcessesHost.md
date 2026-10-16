# ListProcessesHost

具备该进程的主机/容器的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/processes/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    类型，默认为host，包含如下：
    - host：主机
    - container：容器
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --host_ip
    optional    string    query    主机ip
  --host_name
    optional    string    query    主机名称
  --limit
    optional    integer    query    每页显示数量
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
  --path
    optional    string    query    进程可执行文件路径
```

## 请求示例

1. 执行 `hcloud HSS ListProcessesHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListProcessesHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "path": "value"
  }
}
```

```bash
hcloud HSS ListProcessesHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    主机统计信息总数
  data_list.[N].hash
    string    path对应的sha256值
  data_list.[N].host_ip
    string    主机ip
  data_list.[N].host_name
    string    主机名称
  data_list.[N].launch_params
    string    启动参数
  data_list.[N].launch_time
    integer    启动时间
  data_list.[N].process_path
    string    进程可执行文件路径
  data_list.[N].process_pid
    integer    进程pid
  data_list.[N].run_permission
    string    文件权限
  data_list.[N].container_id
    string    容器id
  data_list.[N].container_name
    string    容器名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "container_id": "ce794b8a6071f5fd7e4d142dab7b36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "hash": "xxxxxx96a7ceb67731c0158xxxxxxff8456914d8275d221671d1190e888xxxxx",
      "host_ip": "192.168.0.1",
      "host_name": "ecs-euler-z00800211",
      "launch_params": "",
      "launch_time": 1673504622000,
      "process_path": "/CloudResetPwdUpdateAgent/bin/wrapper",
      "process_pid": 888,
      "run_permission": "rwx------"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
