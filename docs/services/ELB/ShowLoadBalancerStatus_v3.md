# ShowLoadBalancerStatus

查询负载均衡器状态树，包括负载均衡器及其关联的子资源的状态信息。
注意：该接口中的operating_status不一定与对应资源的operating_status相同。
如：当Member的admin_state_up=false且operating_status=OFFLINE时，
该接口返回member的operating_status=DISABLE。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/statuses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ShowLoadBalancerStatus/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statuses.loadbalancer.name
    string    **参数解释**：负载均衡器名称。
    
    **取值范围**：不涉及
  statuses.loadbalancer.provisioning_status
    string    **参数解释**：负载均衡器的配置状态。
    
    **取值范围**：
    - ACTIVE：使用中。
    - PENDING_DELETE：删除中。
  statuses.loadbalancer.listeners.[N].name
    string    **参数解释**：监听器的名称。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].provisioning_status
    string    **参数解释**：监听器的配置状态。
    
    **取值范围**：
    - ACTIVE：使用中。
  statuses.loadbalancer.listeners.[N].pools.[N].provisioning_status
    string    **参数解释**：后端服务器组的配置状态。
    
    **取值范围**：
    - ACTIVE：使用中。
  statuses.loadbalancer.listeners.[N].pools.[N].name
    string    **参数解释**：后端服务器组名称。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.type
    string    **参数解释**：健康检查器协议类型。
    
    **取值范围**：TCP、UDP_CONNECT、HTTP。UDP_CONNECT即UDP协议。
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.id
    string    **参数解释**：健康检查器ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.name
    string    **参数解释**：健康检查器名称。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.provisioning_status
    string    **参数解释**：健康检查器的配置状态。
    
    **取值范围**：ACTIVE表示使用中。
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].provisioning_status
    string    **参数解释**：后端服务器配置状态。
    
    **取值范围**：ACTIVE表示使用中。
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].address
    string    **参数解释**：后端服务器的IP地址。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].protocol_port
    integer    **参数解释**：后端服务器的端口号。
    
    **取值范围**：1-65535
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].id
    string    **参数解释**：后端服务器ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].operating_status
    string    **参数解释**：后端服务器的操作状态。
    
    **取值范围**：
    - ONLINE：后端服务器正常运行。
    - NO_MONITOR：后端服务器健康检查未开启。
    - DISABLED：后端服务器不可用。所属负载均衡器或后端服务器组或该后端服务器的admin_state_up=false时，会出现该状态。注意该状态仅在当前接口中返回。
    - OFFLINE：关联ECS已下线。
    - INITIAL：后端云服务器健康检查打开时的初始状态。
    - UNKNOWN: 后端云服务器组没有绑定监听器或者后端云服务器没有关联ECS等原因，后端云服务器健康检查结果未知。
  statuses.loadbalancer.listeners.[N].pools.[N].id
    string    **参数解释**：后端服务器组ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].pools.[N].operating_status
    string    **参数解释**：后端服务器组的操作状态。
    
    **取值范围**：
    - ONLINE：创建时默认状态，表后端服务器组正常。
    - DEGRADED：该后端服务器组下存在member为的operating_status=OFFLINE。
    - DISABLED：负载均衡器或后端服务器组的admin_state_up=false。
    
    > DEGRADED和DISABLED仅在当前接口返回，
    查询后端服务器组详情等其他接口返回的operating_status字段不存在这两个状态值。
  statuses.loadbalancer.listeners.[N].l7policies.[N].action
    string    **参数解释**：匹配后动作。
    
    **取值范围**：
    - REDIRECT_TO_POOL：转发到后端服务器组。
    - REDIRECT_TO_LISTENER：转发到监听器。
  statuses.loadbalancer.listeners.[N].l7policies.[N].id
    string    **参数解释**：转发策略ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].l7policies.[N].provisioning_status
    string    **参数解释**：转发策略的配置状态。
    
    **取值范围**：
    - ACTIVE: 默认值，表示正常。
    [- ERROR: 表示当前策略与同一监听器下的其他策略存在相同的规则配置。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
  statuses.loadbalancer.listeners.[N].l7policies.[N].name
    string    **参数解释**：转发策略名称。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].id
    string    **参数解释**：L7转发规则ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].type
    string    **参数解释**：匹配内容类型。
    
    **取值范围**：
    - HOST_NAME：域名匹配。
    - PATH：URL路径匹配。
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].provisioning_status
    string    **参数解释**：转发规则的配置状态。
    
    **取值范围**：
    - ACTIVE：使用中，默认值。
    - ERROR：当前规则所属策略与同一监听器下的其他策略存在相同的规则配置。
  statuses.loadbalancer.listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.listeners.[N].operating_status
    string    **参数解释**：监听器的操作状态。
    
    **取值范围**：
    - ONLINE：创建时默认状态，表示监听器正常运行。
    - DEGRADED：该监听器下存在l7policy或l7rule的Provisioning_status=ERROR时返回这个状态。或者状态树该监听器下存在member的operating_status=OFFLINE。
    - DISABLED：负载均衡器或监听器的admin_state_up=false。
    
    > DEGRADED和DISABLED状态仅在当前接口返回，查询监听器详情等其他接口返回字段operating_status不存在这两个状态值。
  statuses.loadbalancer.pools.[N].provisioning_status
    string    **参数解释**：后端服务器组的配置状态。
    
    **取值范围**：
    - ACTIVE：使用中。
  statuses.loadbalancer.pools.[N].name
    string    **参数解释**：后端服务器组名称。
    
    **取值范围**：不涉及
  statuses.loadbalancer.pools.[N].healthmonitor.type
    string    **参数解释**：健康检查器协议类型。
    
    **取值范围**：TCP、UDP_CONNECT、HTTP。UDP_CONNECT即UDP协议。
  statuses.loadbalancer.pools.[N].healthmonitor.id
    string    **参数解释**：健康检查器ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.pools.[N].healthmonitor.name
    string    **参数解释**：健康检查器名称。
    
    **取值范围**：不涉及
  statuses.loadbalancer.pools.[N].healthmonitor.provisioning_status
    string    **参数解释**：健康检查器的配置状态。
    
    **取值范围**：ACTIVE表示使用中。
  statuses.loadbalancer.pools.[N].members.[N].provisioning_status
    string    **参数解释**：后端服务器配置状态。
    
    **取值范围**：ACTIVE表示使用中。
  statuses.loadbalancer.pools.[N].members.[N].address
    string    **参数解释**：后端服务器的IP地址。
    
    **取值范围**：不涉及
  statuses.loadbalancer.pools.[N].members.[N].protocol_port
    integer    **参数解释**：后端服务器的端口号。
    
    **取值范围**：1-65535
  statuses.loadbalancer.pools.[N].members.[N].id
    string    **参数解释**：后端服务器ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.pools.[N].members.[N].operating_status
    string    **参数解释**：后端服务器的操作状态。
    
    **取值范围**：
    - ONLINE：后端服务器正常运行。
    - NO_MONITOR：后端服务器健康检查未开启。
    - DISABLED：后端服务器不可用。所属负载均衡器或后端服务器组或该后端服务器的admin_state_up=false时，会出现该状态。注意该状态仅在当前接口中返回。
    - OFFLINE：关联ECS已下线。
    - INITIAL：后端云服务器健康检查打开时的初始状态。
    - UNKNOWN: 后端云服务器组没有绑定监听器或者后端云服务器没有关联ECS等原因，后端云服务器健康检查结果未知。
  statuses.loadbalancer.pools.[N].id
    string    **参数解释**：后端服务器组ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.pools.[N].operating_status
    string    **参数解释**：后端服务器组的操作状态。
    
    **取值范围**：
    - ONLINE：创建时默认状态，表后端服务器组正常。
    - DEGRADED：该后端服务器组下存在member为的operating_status=OFFLINE。
    - DISABLED：负载均衡器或后端服务器组的admin_state_up=false。
    
    > DEGRADED和DISABLED仅在当前接口返回，
    查询后端服务器组详情等其他接口返回的operating_status字段不存在这两个状态值。
  statuses.loadbalancer.id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  statuses.loadbalancer.operating_status
    string    **参数解释**：负载均衡器的操作状态。
    
    **取值范围**：
    - ONLINE：创建时默认状态，表示负载均衡器正常运行。
    - FROZEN：已冻结。
    - DEGRADED：负载均衡器下存在member的operating_status为OFFLINE时返回这个状态。
    - DISABLED：负载均衡器的admin_state_up属性值为false。
    
    > DEGRADED和DISABLED状态仅在当前接口中返回，查询负载均衡器详情等其他接口不会返回这两个状态值。
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "69c8d429-2ee8-44ee-950e-de3ca1ede6c6",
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
