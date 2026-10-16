# ShowLoadbalancersStatus

查询负载均衡器状态树。可通过该接口查询负载均衡器关联的监听器、后端云服务器组、后端云服务器、健康检查、转发策略、转发规则的主要信息，了解负载均衡器下资源的拓扑情况。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/statuses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    负载均衡器id
```

## 请求示例

```bash
hcloud ELB ShowLoadbalancersStatus/v2 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statuses.loadbalancer.name
    string    负载均衡器名称
  statuses.loadbalancer.id
    string    负载均衡器ID
  statuses.loadbalancer.listeners.[N].id
    string    监听器ID
  statuses.loadbalancer.listeners.[N].name
    string    监听器名称
  statuses.loadbalancer.listeners.[N].pools.[N].id
    string    后端云服务器组ID
  statuses.loadbalancer.listeners.[N].pools.[N].name
    string    后端云服务器组名称
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].id
    string    后端云服务器ID
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].address
    string    后端云服务器的IP地址
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].protocol_port
    integer    后端云服务器的端口号
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].operating_status
    string    后端云服务器的健康检状态；可以为：ONLINE：健康检查在线；OFFLINE：健康检查离线；DISABLED：后端云服务器无对应的弹性云服务器；NO_MONITOR：健康检查未开启
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].provisioning_status
    string    监听器的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.listeners.[N].pools.[N].operating_status
    string    后端云服务器组的操作状态；该字段为预留字段，暂未启用。默认为ONLINE。
  statuses.loadbalancer.listeners.[N].pools.[N].provisioning_status
    string    后端云服务器组的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.id
    string    健康检查ID
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.name
    string    健康检查名称
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.type
    string    健康检查类型
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.provisioning_status
    string    健康检查的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.listeners.[N].l7policies.[N].id
    string    转发策略ID
  statuses.loadbalancer.listeners.[N].l7policies.[N].name
    string    转发策略名称
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].type
    string    转发规则的匹配内容。PATH：匹配请求中的路径；HOST_NAME：匹配请求中的域名
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].id
    string    转发规则ID
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].provisioning_status
    string    转发规则的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.listeners.[N].l7policies.[N].action
    string    转发策略的转发动作；取值：REDIRECT_TO_POOL：转发到后端云服务器组；REDIRECT_TO_LISTENER：重定向到监听器
  statuses.loadbalancer.listeners.[N].l7policies.[N].provisioning_status
    string    健康检查的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.listeners.[N].operating_status
    string    监听器的操作状态；该字段为预留字段，暂未启用。默认为ONLINE。
  statuses.loadbalancer.listeners.[N].provisioning_status
    string    监听器的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.pools.[N].id
    string    后端云服务器组ID
  statuses.loadbalancer.pools.[N].name
    string    后端云服务器组名称
  statuses.loadbalancer.pools.[N].members.[N].id
    string    后端云服务器ID
  statuses.loadbalancer.pools.[N].members.[N].address
    string    后端云服务器的IP地址
  statuses.loadbalancer.pools.[N].members.[N].protocol_port
    integer    后端云服务器的端口号
  statuses.loadbalancer.pools.[N].members.[N].operating_status
    string    后端云服务器的健康检状态；可以为：ONLINE：健康检查在线；OFFLINE：健康检查离线；DISABLED：后端云服务器无对应的弹性云服务器；NO_MONITOR：健康检查未开启
  statuses.loadbalancer.pools.[N].members.[N].provisioning_status
    string    监听器的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.pools.[N].operating_status
    string    后端云服务器组的操作状态；该字段为预留字段，暂未启用。默认为ONLINE。
  statuses.loadbalancer.pools.[N].provisioning_status
    string    后端云服务器组的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.pools.[N].healthmonitor.id
    string    健康检查ID
  statuses.loadbalancer.pools.[N].healthmonitor.name
    string    健康检查名称
  statuses.loadbalancer.pools.[N].healthmonitor.type
    string    健康检查类型
  statuses.loadbalancer.pools.[N].healthmonitor.provisioning_status
    string    健康检查的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  statuses.loadbalancer.operating_status
    string    负载均衡器的操作状态；该字段为预留字段，暂未启用。默认为ONLINE。
  statuses.loadbalancer.provisioning_status
    string    负载均衡器的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statuses": {
    "loadbalancer": {
      "id": "38278031-cfca-44be-81be-a412f618773b",
      "listeners": [
        {
          "id": "eb84c5b4-9bc5-4bee-939d-3900fb05dc7b",
          "l7policies": [],
          "name": "listener-jy-1",
          "operating_status": "ONLINE",
          "pools": [
            {
              "healthmonitor": {
                "id": "7422b51a-0ed2-4702-9429-4f88349276c6",
                "name": "",
                "provisioning_status": "ACTIVE",
                "type": "TCP"
              },
              "id": "c54b3286-2349-4c5c-ade1-e6bb0b26ad18",
              "members": [
                {
                  "address": "192.168.44.11",
                  "id": "7bbf7151-0dce-4087-b316-06c7fa17b894",
                  "operating_status": "ONLINE",
                  "protocol_port": 80,
                  "provisioning_status": "ACTIVE"
                }
              ],
              "name": "pool-jy-1",
              "operating_status": "ONLINE",
              "provisioning_status": "ACTIVE"
            }
          ],
          "provisioning_status": "ACTIVE"
        }
      ],
      "name": "lb-jy",
      "operating_status": "ONLINE",
      "pools": [
        {
          "healthmonitor": {
            "id": "7422b51a-0ed2-4702-9429-4f88349276c6",
            "name": "",
            "provisioning_status": "ACTIVE",
            "type": "TCP"
          },
          "id": "c54b3286-2349-4c5c-ade1-e6bb0b26ad18",
          "members": [
            {
              "address": "192.168.44.11",
              "id": "7bbf7151-0dce-4087-b316-06c7fa17b894",
              "operating_status": "ONLINE",
              "protocol_port": 80,
              "provisioning_status": "ACTIVE"
            }
          ],
          "name": "pool-jy-1",
          "operating_status": "ONLINE",
          "provisioning_status": "ACTIVE"
        }
      ],
      "provisioning_status": "ACTIVE"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
