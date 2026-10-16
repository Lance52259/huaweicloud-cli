# ModifyGaussMySqlProxyRouteMode

设置读写分离路由模式。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/route-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
  --route_mode
    required    integer    body    数据库代理路由模式。
    
    取值范围：
    - 0，表示权重负载模式。
    - 1，表示负载均衡模式（数据库主节点不接受读请求）。
    - 2，表示负载均衡模式（数据库主节点接受读请求）。
  --master_weight
    optional    integer    body    主节点权重：
    - 如果路由模式为0，取值为0~1000。
    - 如果路由模式为1，取值为0。
    - 如果路由模式为2，取值为1。
  --new_node_auto_add_status
    optional    string    body    是否开启新增节点自动加入该Proxy。如果需要设置是否开启新增节点自动加入该Proxy，请联系客服人员添加白名单，加入白名单后，方可输入该字段。
    
    取值范围：
    - ON：开启。
    - OFF：关闭。
  --new_node_weight
    optional    integer    body    新增节点的读权重：
      
    - 如果路由模式为0，新增节点自动加入为ON，取值为0~1000。
    - 如果路由模式不为0或新增节点自动加入为OFF，则可不输入读权重。
    - 如果路由模式不为0或新增节点自动加入为OFF，则可不输入读权重。
  --readonly_nodes.[N].id
    optional    string    body    只读节点ID。
  --readonly_nodes.[N].weight
    optional    integer    body    只读节点权重：
    - 如果路由模式为0，取值为0~1000；
    - 如果路由模式为1或2，取值为0或1。
```

## 请求示例

1. 执行 `hcloud GaussDB ModifyGaussMySqlProxyRouteMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ModifyGaussMySqlProxyRouteMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "master_weight": 1,
    "new_node_auto_add_status": "value",
    "new_node_weight": 1,
    "readonly_nodes": [
      {
        "id": "value",
        "weight": 1
      }
    ],
    "route_mode": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB ModifyGaussMySqlProxyRouteMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87c11411890"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
