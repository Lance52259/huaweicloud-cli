# CreatePool

创建后端服务器组。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/pools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool.lb_algorithm
    required    string    body    **参数解释**：后端服务器组的负载均衡算法。
    
    **约束限制**：
    - 当该字段的取值为SOURCE_IP或QUIC_CID时，后端服务器组绑定的后端服务器的weight字段无效。
    - 只有pool的protocol为QUIC时，才支持QUIC_CID算法。
    [- 不支持QUIC_CID。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    **取值范围**：
    - ROUND_ROBIN：加权轮询算法。
    - LEAST_CONNECTIONS：加权最少连接算法。
    - SOURCE_IP：源IP算法。
    - QUIC_CID：连接ID算法。
    - 2_TUPLE_HASH：二元组hash算法，仅IP类型的pool支持。
    - 3_TUPLE_HASH：三元组hash算法，仅IP类型的pool支持。
    - 5_TUPLE_HASH：五元组hash算法，仅IP类型的pool支持。
    - IP型pool不指定该字段时，默认设置为5_TUPLE_HASH。
    
    **默认取值**：不涉及
    
    [荷兰region不支持QUIC_CID。](tag:dt)
  --pool.protocol
    required    string    body    **参数解释**：后端服务器组的后端协议。
    
    **约束限制**：
    - listener的protocol为UDP时，pool的protocol必须为UDP或QUIC。
    - listener的protocol为TCP时pool的protocol必须为TCP。
    - listener的protocol为IP时，pool的protocol必须为IP。
    - listener的protocol为HTTP时，pool的protocol必须为HTTP。
    - listener的protocol为HTTPS时，pool的protocol必须为HTTP、HTTPS或GRPC。
    - listener的protocol为TERMINATED_HTTPS时，pool的protocol必须为HTTP。
    - listener的protocol为QUIC时，pool的protocol必须为HTTP、HTTPS或GRPC。
    - listener的protocol为TLS时，pool的protocol必须为TLS或TCP（且只能使用ip_version为v4的TCP pool）。
    - 若pool的protocol为QUIC，则必须开启session_persistence且type为SOURCE_IP。
    - 若pool的protocol为GRPC[或GRPCS](tag:not_open)，关联监听器的http2_enable必须为true。
    [- 不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    **取值范围**：TCP、UDP、IP、TLS、GRPC[、GRPCS](tag:not_open)、HTTP、HTTPS和QUIC。
    
    **默认取值**：不涉及
    
    [荷兰region不支持QUIC。](tag:dt)
  --pool.admin_state_up
    optional    boolean    body    **参数解释**：后端服务器组的管理状态。
    
    **约束限制**：只支持设置为true。
    
    **取值范围**：true
    
    **默认取值**：true
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --pool.any_port_enable
    optional    boolean    body    **参数解释**：后端是否开启全端口转发。开启后，后端服务器端口与前端监听器端口保持一致。关闭后，请求会转发给后端服务器protocol_port字段指定端口。
    
    **约束限制**：
    - 仅QUIC,TCP,UDP的pool支持。
    
    **取值范围**：false 不开启，true 开启。
    
    **默认取值**：不涉及
  --pool.az_affinity.az_minimum_healthy_member_count
    optional    integer    body    **参数解释**：后端服务器组单可用区中数量健康度最小阈值，当“后端服务器组单可用区中数量健康度”小于该阈值时，触发可用区异常退避策略。“后端服务器组单可用区中数量健康度”是指在一个后端服务器组中，属于同一个可用区的健康检查结果正常的服务器数量。
    
    **约束限制**：
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时为-1
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时不为-1
    
    **取值范围**：-1至10000的整数，0-10000为数量范围，-1表示采用百分比阈值。
    
    **默认取值**：不涉及
  --pool.az_affinity.az_minimum_healthy_member_percentage
    optional    integer    body    **参数解释**：后端服务器组单可用区百分比健康度最小阈值，当“后端服务器组单可用区百分比健康度”小于该阈值时，触发可用区异常退避策略。“后端服务器组单可用区百分比健康度”是指在一个后端服务器组中，同可用区中健康检查结果正常的服务器数量与该后端服务器组中属于该可用区的后端服务器总数量的比值，百分比结果向上取整。例如：后端服务器组中属于可用区A的后端服务器总数量为3，设置后端服务器组单可用区百分比健康度最小阈值为66时，3x0.66=1.98向上取整为数量阈值2台，即属于可用区A的健康后端数小于2台时触发退避策略；设置后端服务器组单可用区百分比健康度最小阈值为67时，3x0.67=2.01向上取整为数量阈值3台，即属于可用区A的健康后端数小于3台时触发退避策略。
    
    **约束限制**：
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时为-1
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时不为-1
    
    **取值范围**：-1至100的整数，0-100为百分比范围，-1表示采用数量阈值。
    
    **默认取值**：不涉及
  --pool.az_affinity.az_unhealthy_fallback_strategy
    optional    string    body    **参数解释**：后端服务器组单可用区异常退避策略。后端服务器组的健康度小于所配置的最小阈值时，触发该退避策略。forward_to_all_member_of_local_az：转发至同可用区的所有后端服务器，无论健康检查结果是否正常；forward_to_healthy_member_of_remote_az：转发至非同可用区中所有健康检查结果正常的后端服务器；forward_to_all_healthy_member：转发至所有可用区中健康检查结果正常的后端服务器；forward_to_all_member：转发至所有可用区中的所有后端服务器，无论健康检查结果是否正常
    
    **约束限制**：不涉及
    
    **取值范围**：forward_to_all_member_of_local_az，forward_to_healthy_member_of_remote_az，forward_to_all_healthy_member，forward_to_all_member。
    
    **默认取值**：forward_to_all_member_of_local_az
  --pool.az_affinity.enable
    optional    boolean    body    **参数解释**：后端服务器组是否开启可用区亲和。开启后，负载均衡器会按照配置的亲和策略进行转发。
    
    **约束限制**：
    - 仅IP,TCP,UDP的pool支持。
    - TLS监听器绑定的pool不支持。
    - 开启后，原本的pool_health配置失效。
    
    **取值范围**：false不开启，true开启。
    
    **默认取值**：不涉及
  --pool.connection_drain.enable
    optional    boolean    body    **参数解释**：延迟注销功能开关。
    
    **约束限制**：不涉及
    
    **取值范围**：true 开启，false 关闭。
    
    **默认取值**：不涉及
  --pool.connection_drain.timeout
    optional    integer    body    **参数解释**：延迟注销时间。
    
    **约束限制**：不涉及
    
    **取值范围**：10~4000，单位：秒。
    
    **默认取值**：不涉及
  --pool.description
    optional    string    body    **参数解释**：后端服务器组的描述信息。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.enterprise_project_id
    optional    string    body    **参数解释**：资源所属的企业项目ID。创建时不传则资源属于default企业项目，返回enterprise_project_id="0"。
    
    **约束限制**：不能传入空字符串""或不存在的企业项目ID。
    
    **取值范围**：不涉及
    
    **默认取值**："0"
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --pool.ip_version
    optional    string    body    **参数解释**：后端服务器组支持的IP版本。
    
    **约束限制**：不涉及
    
    [**取值范围**：
    - 共享型：固定为v4；
    - 独享型：取值dualstack、v4。当协议为TCP/UDP时，ip_version为dualstack，表示双栈。当协议为HTTP时，ip_version为v4。
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
    
    [**取值范围**：dualstack、v4。当协议为TCP/UDP时，ip_version为dualstack，表示双栈。当协议为HTTP时，ip_version为v4。](tag:hcso_dt)
    
    **默认取值**：不涉及
    
    [不支持IPv6，只会返回v4。](tag:dt)
  --pool.listener_id
    optional    string    body    **参数解释**：后端服务器组关联的监听器的ID。
    
    **约束限制**：
    - listener_id，loadbalancer_id，type至少指定一个。
    [- 独享型实例的后端服务器组loadbalancer_id和listener_id可以都不指定，但共享型实例至少指定一个。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.loadbalancer_id
    optional    string    body    **参数解释**：后端服务器组关联的负载均衡器ID。
    
    **约束限制**：
    - listener_id，loadbalancer_id，type至少指定一个。
    [- 独享型实例的后端服务器组loadbalancer_id和listener_id可以都不指定，但共享型实例至少指定一个。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.member_deletion_protection_enable
    optional    boolean    body    **参数解释**：是否开启后端服务器移除保护。开关开启后，不允许从该ELB后端服务器组下移除后端服务器。
    
    **约束限制**：
    - 开关开启后，移除member会报错拦截，涉及如下API:
      + 级联删除负载均衡器（DELETE /v3/{project_id}/elb/loadbalancers/{loadbalancer_id}/force-elb）
      + 级联删除负载均衡器及关联EIP（POST /v3/{project_id}/elb/loadbalancers/{loadbalancer_id}/delete-cascade）
      + 级联删除监听器（DELETE /v3/{project_id}/elb/listeners/{listener_id}/force）
      + 级联删除后端服务器组（DELETE /v3/{project_id}/elb/pools/{pool_id}/delete-cascade）
      + 删除后端服务器（DELETE /v3/{project_id}/elb/pools/{pool_id}/members/{member_id}）
      + 批量删除后端服务器（POST /v3/{project_id}/elb/pools/{pool_id}/members/batch-delete）
    
    **取值范围**：false 不开启，true 开启。
    
    **默认取值**：false
    
    > 退场时需要先关闭所有资源的删除保护开关。
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --pool.name
    optional    string    body    **参数解释**：后端服务器组的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.pool_health.minimum_healthy_member_count
    optional    integer    body    **参数解释**：当健康检查在线的member个数小于该个数，判定pool的state为不健康。
    
    **取值范围**：
    - 0：默认值，不生效。
    - 1：全下线转发生效。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  --pool.project_id
    optional    string    body    **参数解释**：后端服务器组所属的项目ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.protection_reason
    optional    string    body    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **约束限制**：仅当protection_status为consoleProtection时有效。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
    
    **默认取值**：不涉及
  --pool.protection_status
    optional    string    body    **参数解释**：修改保护状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
    
     **默认取值**：不涉及
  --pool.public_border_group
    optional    string    body    **参数解释**：公网边界组。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    **默认取值**：不涉及
  --pool.quic_cid_hash_strategy.len
    optional    integer    body    **参数解释**：表示hash的时候取CID的长度。
    
    **约束限制**：仅当负载均衡算法为QUIC_CID的时候才生效。
    
    **取值范围**：1-20
    
    **默认取值**：3
  --pool.quic_cid_hash_strategy.offset
    optional    integer    body    **参数解释**：表示hash的时候取CID的偏移量。
    
    **约束限制**：仅当负载均衡算法为QUIC_CID的时候才生效。
    
    **取值范围**：0-19
    
    **默认取值**：1
  --pool.session_persistence.cookie_name
    optional    string    body    **参数解释**：cookie名称。
    
    **约束限制**：
    - 只有当type为APP_COOKIE时才有效。其他情况下传该字段会报错。
    - 网关型LB，不支持该特性，请勿使用。
    
    **取值范围**：最大长度1024个字符。
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_eu,hcso_dt)
  --pool.session_persistence.persistence_timeout
    optional    integer    body    **参数解释**：会话保持的时间。
    
    **约束限制**：当type为APP_COOKIE时不生效。
    
    **取值范围**：
    - 若pool的protocol为TCP、UDP则范围为[1,60]（分钟），默认值1；
    - 若pool的protocol为HTTP和HTTPS则范围为[1,1440]（分钟），默认值1440。
    
    **默认取值**：不涉及
  --pool.session_persistence.type
    optional    string    body    **参数解释**：会话保持类型。
    
    [**约束限制**：
    - 当pool的protocol为TCP、UDP，无论type取值如何，都会被忽略，会话保持只按SOURCE_IP生效；
    - 当pool的protocol为HTTP、HTTPS时。type可以为HTTP_COOKIE和APP_COOKIE，其他取值会话保持失效。
    - 若pool的protocol为QUIC，则必须开启session_persistence且type为SOURCE_IP。
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,srg,fcs,dt)
    
    [**约束限制**：
    - 当pool的protocol为TCP、UDP，无论type取值如何，都会被忽略，会话保持只按SOURCE_IP生效；
    - 当pool的protocol为HTTP、HTTPS时。type只能为HTTP_COOKIE，其他取值会话保持失效。](tag:hws_eu,hcso_dt)
    
    **取值范围**：
    - SOURCE_IP：基于源IP地址的会话保持，也就是根据客户端的源IP地址将流量持续转发到同一后端服务器（member）。
    - HTTP_COOKIE：通过在HTTP响应中插入一个特殊的Cookie，实现会话保持。负载均衡会在后续请求中识别该Cookie，并将请求转发到对应的后端服务器。
    - APP_COOKIE：基于应用层Cookie的会话保持。与HTTP_COOKIE不同的是，APP_COOKIE要求后端服务在响应中插入一个指定名称的Cookie，负载均衡器识别后，将后续请求转发到相同后端member。
    
    **默认取值**：不涉及
    
    [荷兰region不支持QUIC。](tag:dt)
    [不支持QUIC。](tag:tm)
  --pool.slow_start.duration
    optional    integer    body    **参数解释**：慢启动的持续时间。
    
    **约束限制**：不涉及
    
    **取值范围**：30-1200，单位：秒。
    
    **默认取值**：30
  --pool.slow_start.enable
    optional    boolean    body    **参数解释**：慢启动的开关。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：开启。
    - false：关闭。
    
    **默认取值**：false
  --pool.type
    optional    string    body    **参数解释**：后端服务器组的类型。
    
    **约束限制**：
    - 不传表示允许任意类型的后端，并返回type为空字符串。
    - listener_id，loadbalancer_id，type至少指定一个。
    [- 独享型实例的后端服务器组loadbalancer_id和listener_id可以都不指定，但共享型实例至少指定一个。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **取值范围**：
    - instance：允许任意类型的后端，type指定为该类型时，vpc_id是必选字段。
    - ip：只能添加IP类型后端，type指定为该类型时，vpc_id不允许指定。pool的protocol为IP时，type不允许设置为ip。
    
    **默认取值**：不涉及
  --pool.vpc_id
    optional    string    body    **参数解释**：后端服务器组关联的虚拟私有云的ID。
    
    **约束限制**：
    - 只能挂载到该虚拟私有云下。
    - 只能添加该虚拟私有云下的后端服务器或跨VPC的后端服务器。
    - type必须指定为instance。
    - pool的protocol为IP时，必须指定vpc_id，且与LB的vpc_id相同。
    - 若未指定vpc_id，则后续添加后端服务器时，vpc_id由后端服务器所在的虚拟私有云确定。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB CreatePool/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreatePool/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "pool": {
      "admin_state_up": true,
      "any_port_enable": true,
      "az_affinity": {
        "az_minimum_healthy_member_count": 0,
        "az_minimum_healthy_member_percentage": 0,
        "az_unhealthy_fallback_strategy": "string",
        "enable": true
      },
      "connection_drain": {
        "enable": true,
        "timeout": 0
      },
      "description": "string",
      "enterprise_project_id": "string",
      "ip_version": "string",
      "lb_algorithm": "string",
      "listener_id": "string",
      "loadbalancer_id": "string",
      "member_deletion_protection_enable": true,
      "name": "string",
      "pool_health": {
        "minimum_healthy_member_count": 0
      },
      "project_id": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "protocol": "string",
      "public_border_group": "string",
      "quic_cid_hash_strategy": {
        "len": 0,
        "offset": 0
      },
      "session_persistence": {
        "cookie_name": "string",
        "persistence_timeout": 0,
        "type": "SOURCE_IP"
      },
      "slow_start": {
        "duration": 0,
        "enable": true
      },
      "type": "string",
      "vpc_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB CreatePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  pool.admin_state_up
    boolean    **参数解释**：后端服务器组的管理状态。只支持设置为true。
    
    **取值范围**：true 启用。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  pool.az_affinity.enable
    boolean    **参数解释**：后端服务器组是否开启可用区亲和。开启后，负载均衡器会按照配置的亲和策略进行转发。
    
    **约束限制**：
    - 仅IP,TCP,UDP的pool支持。
    - TLS监听器绑定的pool不支持。
    - 开启后，原本的pool_health配置失效。
    
    **取值范围**：false不开启，true开启。
    
    **默认取值**：不涉及
  pool.az_affinity.az_minimum_healthy_member_percentage
    integer    **参数解释**：后端服务器组单可用区百分比健康度最小阈值，当“后端服务器组单可用区百分比健康度”小于该阈值时，触发可用区异常退避策略。“后端服务器组单可用区百分比健康度”是指在一个后端服务器组中，同可用区中健康检查结果正常的服务器数量与该后端服务器组中属于该可用区的后端服务器总数量的比值，百分比结果向上取整。例如：后端服务器组中属于可用区A的后端服务器总数量为3，设置后端服务器组单可用区百分比健康度最小阈值为66时，3x0.66=1.98向上取整为数量阈值2台，即属于可用区A的健康后端数小于2台时触发退避策略；设置后端服务器组单可用区百分比健康度最小阈值为67时，3x0.67=2.01向上取整为数量阈值3台，即属于可用区A的健康后端数小于3台时触发退避策略。
    
    **约束限制**：
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时为-1
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时不为-1
    
    **取值范围**：-1至100的整数，0-100为百分比范围，-1表示采用数量阈值。
    
    **默认取值**：不涉及
  pool.az_affinity.az_minimum_healthy_member_count
    integer    **参数解释**：后端服务器组单可用区中数量健康度最小阈值，当“后端服务器组单可用区中数量健康度”小于该阈值时，触发可用区异常退避策略。“后端服务器组单可用区中数量健康度”是指在一个后端服务器组中，属于同一个可用区的健康检查结果正常的服务器数量。
    
    **约束限制**：
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时为-1
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时不为-1
    
    **取值范围**：-1至10000的整数，0-10000为数量范围，-1表示采用百分比阈值。
    
    **默认取值**：不涉及
  pool.az_affinity.az_unhealthy_fallback_strategy
    string    **参数解释**：后端服务器组单可用区异常退避策略。后端服务器组的健康度小于所配置的最小阈值时，触发该退避策略。forward_to_all_member_of_local_az：转发至同可用区的所有后端服务器，无论健康检查结果是否正常；forward_to_healthy_member_of_remote_az：转发至非同可用区中所有健康检查结果正常的后端服务器；forward_to_all_healthy_member：转发至所有可用区中健康检查结果正常的后端服务器；forward_to_all_member：转发至所有可用区中的所有后端服务器，无论健康检查结果是否正常
    
    **约束限制**：不涉及
    
    **取值范围**：forward_to_all_member_of_local_az，forward_to_healthy_member_of_remote_az，forward_to_all_healthy_member，forward_to_all_member。
    
    **默认取值**：forward_to_all_member_of_local_az
  pool.description
    string    **参数解释**：后端服务器组的描述信息。
    
    **取值范围**：不涉及
  pool.healthmonitor_id
    string    **参数解释**：后端服务器组关联的健康检查的ID。
    
    **取值范围**：不涉及
  pool.id
    string    **参数解释**：后端服务器组的ID。
    
    **取值范围**：不涉及
  pool.lb_algorithm
    string    **参数解释**：后端服务器组的负载均衡算法。
    
    **取值范围**：
    - ROUND_ROBIN：加权轮询算法。
    - LEAST_CONNECTIONS：加权最少连接算法。
    - SOURCE_IP：源IP算法。
    - QUIC_CID：连接ID算法。
    - 2_TUPLE_HASH：二元组hash算法，仅IP类型的pool支持。
    - 3_TUPLE_HASH：三元组hash算法，仅IP类型的pool支持。
    - 5_TUPLE_HASH：五元组hash算法，仅IP类型的pool支持。
    - IP型pool不指定该字段时，默认设置为5_TUPLE_HASH。
    
    [不支持QUIC_CID算法。](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    [荷兰region不支持QUIC_CID。](tag:dt)
  pool.listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  pool.loadbalancers.[N].id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  pool.members.[N].id
    string    **参数解释**：后端服务器ID。
    
    **取值范围**：不涉及
  pool.name
    string    **参数解释**：后端服务器组的名称。
    
    **取值范围**：不涉及
  pool.project_id
    string    **参数解释**：后端服务器组所在的项目ID。
    
    **取值范围**：不涉及
  pool.protocol
    string    **参数解释**：后端服务器组的后端协议。
    
    **取值范围**：TCP、UDP、IP、TLS、GRPC[、GRPCS](tag:not_open)、HTTP、HTTPS和QUIC。
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    [荷兰region不支持QUIC。](tag:dt)
  pool.session_persistence.cookie_name
    string    **参数解释**：cookie名称。
    
    **取值范围**：最大长度1024个字符。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hcso_dt)
  pool.session_persistence.type
    string    **参数解释**：会话保持类型。
    
    **取值范围**：
    - SOURCE_IP：基于源IP地址的会话保持，也就是根据客户端的源IP地址将流量持续转发到同一后端服务器（member）。
    - HTTP_COOKIE：通过在HTTP响应中插入一个特殊的Cookie，实现会话保持。负载均衡会在后续请求中识别该Cookie，并将请求转发到对应的后端服务器。
    - APP_COOKIE：基于应用层Cookie的会话保持。与HTTP_COOKIE不同的是，APP_COOKIE要求后端服务在响应中插入一个指定名称的Cookie，负载均衡器识别后，将后续请求转发到相同后端member。
    
    [荷兰region不支持QUIC。](tag:dt)
    [不支持QUIC。](tag:tm)
  pool.session_persistence.persistence_timeout
    integer    **参数解释**：会话保持的时间。当type为APP_COOKIE时不生效。
    
    **取值范围**：
    - 若pool的protocol为TCP、UDP和QUIC则范围为[1,60]（分钟），默认值1。
    - 若pool的protocol为HTTP和HTTPS则范围为[1,1440]（分钟），默认值1440。
    
    [荷兰region不支持QUIC。](tag:dt)
  pool.ip_version
    string    **参数解释**：后端服务器组支持的IP版本。
    
    [**取值范围**：
    - 共享型：固定为v4；
    - 独享型：取值dualstack、v4。当协议为TCP/UDP时，ip_version为dualstack，表示双栈。当协议为HTTP时，ip_version为v4。
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
    
    [**取值范围**：dualstack、v4。当协议为TCP/UDP时，ip_version为dualstack，表示双栈。当协议为HTTP时，ip_version为v4。](tag:hcso_dt)
    
    [不支持IPv6，只会返回v4。](tag:dt)
  pool.slow_start.enable
    boolean    **参数解释**：慢启动的开关。
    
    **取值范围**：
    - true：开启。
    - false：关闭。
  pool.slow_start.duration
    integer    **参数解释**：慢启动的持续时间。
    
    **取值范围**：30-1200，单位：秒。
  pool.member_deletion_protection_enable
    boolean    **参数解释**：是否开启后端服务器移除保护。开关开启后，不允许从该ELB后端服务器组下移除后端服务器。
    
    **取值范围**：false不开启，true开启。
    
    > 退场时需要先关闭所有资源的删除保护开关。
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  pool.created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pool.updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pool.vpc_id
    string    **参数解释**：后端服务器组关联的虚拟私有云的ID。
    
    **取值范围**：不涉及
  pool.type
    string    **参数解释**：后端服务器组的类型。
    
    **取值范围**：
    - instance：允许任意类型的后端，type指定为该类型时，vpc_id是必选字段。
    - ip：只能添加IP类型后端，type指定为该类型时，vpc_id不允许指定。pool的protocol为IP时，type不允许设置为ip。]
    - 空字符串（""）：允许任意类型的后端
  pool.protection_status
    string    **参数解释**：修改保护状态。
    
    **取值范围**：
    - nonProtection: 不保护。
    - consoleProtection: 控制台修改保护。
  pool.protection_reason
    string    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
  pool.any_port_enable
    boolean    **参数解释**：后端是否开启全端口转发。开启后，后端服务器端口与前端监听器端口保持一致。关闭后，请求会转发给后端服务器protocol_port字段指定端口。
    
    **取值范围**：false 不开启，true 开启。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pool.connection_drain.enable
    boolean    **参数解释**：延迟注销功能开关。
    
    **约束限制**：不涉及
    
    **取值范围**：true 开启，false 关闭。
    
    **默认取值**：不涉及
  pool.connection_drain.timeout
    integer    **参数解释**：延迟注销时间。
    
    **约束限制**：不涉及
    
    **取值范围**：10~4000，单位：秒。
    
    **默认取值**：不涉及
  pool.enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  pool.pool_health.minimum_healthy_member_count
    integer    **参数解释**：当健康检查在线的member个数小于该个数，判定pool的state为不健康。
    
    **取值范围**：
    - 0：默认值，不生效。
    - 1：全下线转发生效。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pool.public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pool.quic_cid_hash_strategy.len
    integer    **参数解释**：表示hash的时候取CID的长度。
    
    **约束限制**：仅当负载均衡算法为QUIC_CID的时候才生效。
    
    **取值范围**：1-20
    
    **默认取值**：3
  pool.quic_cid_hash_strategy.offset
    integer    **参数解释**：表示hash的时候取CID的偏移量。
    
    **约束限制**：仅当负载均衡算法为QUIC_CID的时候才生效。
    
    **取值范围**：0-19
    
    **默认取值**：1
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "pool": {
    "admin_state_up": true,
    "any_port_enable": false,
    "az_affinity": {
      "az_minimum_healthy_member_count": 1,
      "az_minimum_healthy_member_percentage": -1,
      "az_unhealthy_fallback_strategy": "forward_to_all_member_of_local_az",
      "enable": true
    },
    "connection_drain": {
      "enable": true,
      "timeout": 300
    },
    "created_at": "2024-08-19T17:49:53Z",
    "description": "",
    "enterprise_project_id": "0",
    "healthmonitor_id": "a5f47d4c-1187-402f-849c-c0a7767e36f5",
    "id": "00ed68a5-8784-424e-8936-8dbb7a9d41e9",
    "ip_version": "dualstack",
    "lb_algorithm": "ROUND_ROBIN",
    "listeners": [],
    "loadbalancers": [],
    "member_deletion_protection_enable": false,
    "members": [
      {
        "id": "87b1130c-80dc-493d-b98a-add98ea4c6a2"
      }
    ],
    "name": "my pool",
    "pool_health": {
      "minimum_healthy_member_count": 0
    },
    "project_id": "0c1503d710984bad92306faea3654dfd",
    "protection_reason": "",
    "protection_status": "nonProtection",
    "protocol": "TCP",
    "public_border_group": "center",
    "quic_cid_hash_strategy": null,
    "session_persistence": null,
    "slow_start": null,
    "type": "instance",
    "updated_at": "2024-09-09T09:21:05Z",
    "vpc_id": "651594cf-18a0-4a77-942f-1a4ae216c123"
  },
  "request_id": "2d974978-0733-404d-a21a-b29204f4803a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
