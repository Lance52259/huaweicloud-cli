# CreatePool

创建后端云服务器组。将多个后端云服务器添加到后端云服务器组中后，请求会在后端云服务器间按后端云服务器组的负载均衡算法和后端云服务器的权重来做请求分发。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/elb/pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool.lb_algorithm
    required    string    body    后端云服务器组的负载均衡算法，取值：ROUND_ROBIN：加权轮询算法；LEAST_CONNECTIONS：加权最少连接算法；SOURCE_IP：源IP算法；当该字段的取值为SOURCE_IP时，后端云服务器组绑定的后端云服务器的weight字段无效。
  --pool.protocol
    required    string    body    后端云服务器组的后端协议。取值：UDP、TCP、HTTP。当指定istener_id创建后端云服务器组时，后端云服务器组的protocol和它关联的监听器的protocol有如下关系：监听器的protocol为TCP时，后端云服务器组的protocol必须为TCP。监听器的protocol为UDP时，后端云服务器组的protocol必须为UDP。监听器的protocol为HTTP或TERMINATED_HTTPS时，后端云服务器组的protocol必须为HTTP。
  --pool.admin_state_up
    optional    boolean    body    后端云服务器组的管理状态。只支持设定为true，该字段的值无实际意义。
  --pool.description
    optional    string    body    后端云服务器组的描述信息
  --pool.listener_id
    optional    string    body    后端云服务器组关联的监听器的ID。listener_id和loadbalancer_id中至少指定一个。
  --pool.loadbalancer_id
    optional    string    body    后端云服务器组关联的负载均衡器ID。listener_id和loadbalancer_id中至少指定一个。
  --pool.name
    optional    string    body    后端云服务器组的名称。
  --pool.protection_reason
    optional    string    body    设置保护的原因
    >仅当protection_status为consoleProtection时有效。
  --pool.protection_status
    optional    string    body    修改保护状态, 取值：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
  --pool.session_persistence.cookie_name
    optional    string    body    cookie的名称。只有当会话保持的类型是APP_COOKIE时可以指定。
  --pool.session_persistence.persistence_timeout
    optional    integer    body    会话保持的超时时间。取值范围：[1,60]（分钟）：当后端云服务器的protocol为TCP、UDP时[1,1440]（分钟）：当后端云服务器的protocol为HTTP时。当type为APP_COOKIE时该字段不生效。
  --pool.session_persistence.type
    optional    string    body    会话保持的类型。SOURCE_IP：根据请求的源IP，将同一IP的请求发送到同一个后端云服务器上。HTTP_COOKIE：客户端第一次发送请求时，负载均衡器自动生成cookie并将该cookie插入响应消息中，后续请求会发送到处理第一个请求的后端云服务器上。APP_COOKIE：客户端第一次发送请求时，后端服务器生成cookie并将该cookie插入响应消息中，后续请求会发送到处理第一个请求的后端云服务器上。当后端云服务器的protocol为TCP时，只按SOURCE_IP生效当后端云服务器的protocol为HTTP时，只按HTTP_COOKIE或APP_COOKIE生效
  --pool.tenant_id
    optional    string    body    后端云服务器组所在的项目ID。
```

## 请求示例

1. 执行 `hcloud ELB CreatePool/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreatePool/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "pool": {
      "admin_state_up": true,
      "description": "value",
      "lb_algorithm": "value",
      "listener_id": "value",
      "loadbalancer_id": "value",
      "name": "value",
      "protection_reason": "value",
      "protection_status": "value",
      "protocol": "value",
      "session_persistence": {
        "cookie_name": "value",
        "persistence_timeout": 1,
        "type": "value"
      },
      "tenant_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreatePool/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  pool.id
    string    后端云服务器组的ID
  pool.project_id
    string    后端云服务器组所在的项目ID。
  pool.tenant_id
    string    后端云服务器组所在的项目ID。
  pool.name
    string    后端云服务器组的名称。
  pool.description
    string    后端云服务器组的描述信息
  pool.admin_state_up
    boolean    后端云服务器组的管理状态。只支持设定为true，该字段的值无实际意义。
  pool.loadbalancers.[N].id
    string    资源ID
  pool.listeners.[N].id
    string    资源ID
  pool.members.[N].id
    string    资源ID
  pool.healthmonitor_id
    string    后端云服务器组关联的健康检查的ID。
  pool.session_persistence.type
    string    会话保持的类型。SOURCE_IP：根据请求的源IP，将同一IP的请求发送到同一个后端云服务器上。HTTP_COOKIE：客户端第一次发送请求时，负载均衡器自动生成cookie并将该cookie插入响应消息中，后续请求会发送到处理第一个请求的后端云服务器上。APP_COOKIE：客户端第一次发送请求时，后端服务器生成cookie并将该cookie插入响应消息中，后续请求会发送到处理第一个请求的后端云服务器上。当后端云服务器的protocol为TCP时，只按SOURCE_IP生效当后端云服务器的protocol为HTTP时，只按HTTP_COOKIE或APP_COOKIE生效
  pool.session_persistence.cookie_name
    string    cookie的名称。只有当会话保持的类型是APP_COOKIE时可以指定。
  pool.session_persistence.persistence_timeout
    integer    会话保持的超时时间。取值范围：[1,60]（分钟）：当后端云服务器的protocol为TCP、UDP时[1,1440]（分钟）：当后端云服务器的protocol为HTTP时。当type为APP_COOKIE时该字段不生效。
  pool.protocol
    string    后端云服务器组的后端协议。
  pool.lb_algorithm
    string    后端云服务器组的负载均衡算法，取值：ROUND_ROBIN：加权轮询算法；LEAST_CONNECTIONS：加权最少连接算法；SOURCE_IP：源IP算法。当该字段的取值为SOURCE_IP时，后端云服务器组绑定的后端云服务器的weight字段无效。
  pool.protection_status
    string    修改保护状态, 取值：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
  pool.protection_reason
    string    设置保护的原因
    >仅当protection_status为consoleProtection时有效。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "pool": {
    "admin_state_up": true,
    "description": "some description",
    "healthmonitor_id": "884dbec7-a8e3-4cb1-819c-2f53a1511a91",
    "id": "0551cd66-97bd-4f45-a2e7-9cbda1f126ef",
    "lb_algorithm": "ROUND_ROBIN",
    "listeners": [
      {
        "id": "56bb30ae-c067-42a9-bf02-dd1f26c01355"
      }
    ],
    "loadbalancers": [
      {
        "id": "10ecacba-c30b-4d5b-b228-7ba012dd1fcf"
      }
    ],
    "members": [
      {
        "id": "577f907d-3bde-496d-a6e2-7d618fe3ff18"
      }
    ],
    "name": "mypool",
    "project_id": "08e8157e9200d3ad2fdcc0076d50c484",
    "protection_reason": "",
    "protection_status": "nonProtection",
    "protocol": "TCP",
    "session_persistence": null,
    "tenant_id": "08e8157e9200d3ad2fdcc0076d50c484"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
