# AddClusterPort

创建集群模式端口

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/port`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --cluster_id
    required    string    body    集群id
  --elb_id
    required    string    body    elb id。端口映射将会在该elb中创建
  --lb_listener_port
    required    integer    body    将在elb中为代理通道创建的监听器的端口
  --mode
    required    string    body    新增的端口的模式。除了VPN外，其他类型的服务只支持 PROXY
  --server_port
    required    integer    body    将在elb中为代理通道创建的后端服务组中后端服务器的端口。无默认值。
  --tunnel_lb_listener_port
    optional    integer    body    将在elb中给VPN隧道创建的监听器的端口。当mode=TUNNEL时，必填
  --tunnel_server_port
    optional    integer    body    将在elb中给VPN隧道创建的后端服务组中后端服务器的端口。
    当mode=TUNNEL时，必填，有默认值:20706。
```

## 请求示例

1. 执行 `hcloud CPCS AddClusterPort --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS AddClusterPort --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": "value",
    "elb_id": "value",
    "lb_listener_port": 1,
    "mode": "value",
    "server_port": 1,
    "tunnel_lb_listener_port": 1,
    "tunnel_server_port": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CPCS AddClusterPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    uuid
  cluster_id
    string    该端口归属的集群id
  elb_id
    string    租户的elbId
  elb_ip
    string    租户的elb的ip
  mode
    string    PROXY：代理模式端口
    TUNNEL：隧道模式自定端口
    TUNNEL_FIXED：隧道模式的固定隧道端口
  listener_port
    integer    elb监听端口
  listener_id
    string    elb监听器id
  server_group_port
    integer    后端服务组绑定的后端服务器的业务端口
  server_group_id
    string    后端服务组id
  project_id
    string    项目id
  validate_time
    string    最后验证时间
  wrong
    boolean    资源是否异常。
    由于该接口功能是cpcs操作租户的elb。而租户是可以二次操作cpcs创建的端口映射的。cpcs提供了一个检测接口，用以检测cpcs创建的这一套监听端口是否有误。
  wrong_msg
    string    若端口有误。即wrong=true时。该字段描述错误的地方
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "string",
  "elb_id": "string",
  "elb_ip": "string",
  "id": "string",
  "listener_id": "string",
  "listener_port": 0,
  "mode": "PROXY",
  "project_id": "string",
  "server_group_id": "string",
  "server_group_port": 0,
  "validate_time": "string",
  "wrong": true,
  "wrong_msg": "后端服务组中后端服务器的数量不对"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
