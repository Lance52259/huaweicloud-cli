# ListClusterPort

列出当前集群下的所有集群模式端口

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/port`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
```

## 请求示例

```bash
hcloud CPCS ListClusterPort --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    端口总数
  result.[N].id
    string    uuid
  result.[N].cluster_id
    string    该端口归属的集群id
  result.[N].elb_id
    string    租户的elbId
  result.[N].elb_ip
    string    租户的elb的ip
  result.[N].mode
    string    PROXY：代理模式端口
    TUNNEL：隧道模式自定端口
    TUNNEL_FIXED：隧道模式的固定隧道端口
  result.[N].listener_port
    integer    elb监听端口
  result.[N].listener_id
    string    elb监听器id
  result.[N].server_group_port
    integer    后端服务组绑定的后端服务器的业务端口
  result.[N].server_group_id
    string    后端服务组id
  result.[N].project_id
    string    项目id
  result.[N].validate_time
    string    最后验证时间
  result.[N].wrong
    boolean    资源是否异常。
    由于该接口功能是cpcs操作租户的elb。而租户是可以二次操作cpcs创建的端口映射的。cpcs提供了一个检测接口，用以检测cpcs创建的这一套监听端口是否有误。
  result.[N].wrong_msg
    string    若端口有误。即wrong=true时。该字段描述错误的地方
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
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
      "validate_time": "2025-07-15 17:29:59",
      "wrong": true,
      "wrong_msg": "后端服务组中后端服务器的数量不对"
    },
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
      "validate_time": "2025-07-15 17:29:59",
      "wrong": true,
      "wrong_msg": "后端服务组中后端服务器的数量不对"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
