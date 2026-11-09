# CreateMasterSlavePool

创建主备后端服务器组。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/master-slave-pools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool.healthmonitor.delay
    required    integer    body    **参数解释**：健康检查间隔。
    
    **约束限制**：不涉及
    
    **取值范围**：1-50，单位：秒。
    
    **默认取值**：不涉及
  --pool.healthmonitor.max_retries
    required    integer    body    **参数解释**：健康检查连续成功多少次后，将后端服务器的健康检查状态由OFFLINE判定为ONLINE。
    
    **约束限制**：不涉及
    
    **取值范围**：1-10
    
    **默认取值**：不涉及
  --pool.healthmonitor.timeout
    required    integer    body    **参数解释**：一次健康检查请求的超时时间。建议该值小于delay的值。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.healthmonitor.type
    required    string    body    **参数解释**：健康检查请求协议。
    
    **约束限制**：
    - 若pool的protocol为QUIC，则type只能是UDP_CONNECT。
    - 若pool的protocol为UDP，则type只能UDP_CONNECT。
    - 若pool的protocol为TCP，则type可以是TCP、HTTP、HTTPS。
    - 若pool的protocol为HTTP，则type可以是TCP、HTTP、HTTPS。
    - 若pool的protocol为HTTPS，则type可以是TCP、HTTP、HTTPS。
    [- 不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    [- 荷兰region不支持QUIC。](tag:dt)
    
    **取值范围**：TCP、UDP_CONNECT、HTTP、HTTPS。UDP_CONNECT即UDP协议。
    
    **默认取值**：不涉及
  --pool.lb_algorithm
    required    string    body    **参数解释**：后端服务器组的负载均衡算法。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - ROUND_ROBIN：加权轮询算法。
    - LEAST_CONNECTIONS：加权最少连接算法。
    - SOURCE_IP：源IP算法。
    - QUIC_CID：连接ID算法。
    
    **默认取值**：不涉及
    
    [不支持QUIC_CID。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    [荷兰region不支持QUIC_CID。](tag:dt)
  --pool.members.[N].address
    required    string    body    **参数解释**：后端服务器对应的IP地址。
    
    **约束限制**：
    - 若subnet_cidr_id为空，表示添加IP类型后端，此时address必须为**私网IPv4**地址。
    - 若subnet_cidr_id不为空，表示是一个关联到ECS的后端服务器。该IP地址必须在subnet_cidr_id对应的子网网段中，可以是**私网IPv4**或IPv6。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  --pool.members.[N].role
    required    string    body    **参数解释**：后端服务器的主备状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - master：主后端服务器。
    - slave：备后端服务器。
    
    **默认取值**：不涉及
  --pool.protocol
    required    string    body    **参数解释**：后端服务器组的后端协议。
    
    **约束限制**：
    - listener的protocol为UDP时，pool的protocol必须为UDP或QUIC。
    - listener的protocol为TCP时，pool的protocol必须为TCP。
    - listener的protocol为TLS时，pool的protocol必须为TLS或TCP（且只能使用ip_version为v4的TCP pool）。
    - 其他协议监听器不支持主备后端服务器组。
    
    **取值范围**：TCP、UDP、QUIC、TLS。
    
    **默认取值**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    [荷兰region不支持QUIC。](tag:dt)
  --pool.type
    required    string    body    **参数解释**：后端服务器组的类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - instance：允许任意类型的后端，type指定为该类型时，vpc_id是必选字段。
    - ip：只能添加IP类型后端，type指定为该类型时，vpc_id不允许指定。
    
    **默认取值**：不涉及
  --pool.any_port_enable
    optional    boolean    body    **参数解释**：后端是否开启全端口转发。开启后，后端服务器端口与前端监听器端口保持一致。关闭后，请求会转发给后端服务器protocol_port字段指定端口。
    
    **约束限制**：仅QUIC,TCP,UDP的pool支持。
    
    **取值范围**：false 不开启，true 开启。
    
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
  --pool.healthmonitor.domain_name
    optional    string    body    **参数解释**：发送健康检查请求的域名。
    
    **约束限制**：当type为HTTP/HTTPS时生效。
    
    **取值范围**：以数字或字母开头，只能包含数字、字母、’-’、’.’。
    
    **默认取值**：null，表示使用负载均衡器的vip作为http请求的目的地址。
  --pool.healthmonitor.expected_codes
    optional    string    body    **参数解释**：期望响应状态码。
    
    **约束限制**：该字段仅在HTTP/HTTPS/GRPC协议下有效，其他协议可以设置但不会生效。
    
    **取值范围**：
    - 单值：单个返回码，例如200。
    - 列表：多个特定返回码，例如200，202。
    - 区间：一个返回码区间，例如200-204
    
    **默认取值**：若健康检查type为GRPC，则默认值为0，其他为200。
  --pool.healthmonitor.http_method
    optional    string    body    **参数解释**：HTTP请求方法。
    
    **约束限制**：当type为HTTP/HTTPS时生效。
    
    **取值范围**：GET、HEAD、POST
    
    **默认取值**：GET
  --pool.healthmonitor.max_retries_down
    optional    integer    body    **参数解释**：健康检查连续失败多少次后，将后端服务器的健康检查状态由ONLINE判定为OFFLINE。
    
    **约束限制**：不涉及
    
    **取值范围**：1-10
    
    **默认取值**：3
  --pool.healthmonitor.monitor_port
    optional    integer    body    **参数解释**：健康检查端口号。
    
    **约束限制**：不涉及
    
    **取值范围**：1-65535
    
    **默认取值**：null，表示使用后端服务器端口号。
  --pool.healthmonitor.name
    optional    string    body    **参数解释**：健康检查名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.healthmonitor.url_path
    optional    string    body    **参数解释**：健康检查请求的请求路径，以"/"开头。
    
    **约束限制**：当type为HTTP/HTTPS时生效。
    
    **取值范围**：支持使用字母、数字和短划线（-）、正斜线（/）、半角句号（.）、百分号（%）、半角问号（?）、井号（#）和and（&）以及扩展字符集_;~!()*[]@$^:',+
    
    **默认取值**："/"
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
    
    **约束限制**：listener_id，loadbalancer_id，type至少指定一个。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.loadbalancer_id
    optional    string    body    **参数解释**：后端服务器组关联的LB的ID。
    
    **约束限制**：listener_id，loadbalancer_id，type至少指定一个。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.members.[N].admin_state_up
    optional    boolean    body    **参数解释**：后端服务器的管理状态。
    
    **约束限制**：虽然创建、更新请求支持该字段，但实际取值决定于后端服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
    
    **取值范围**：true 弹性云服务器存在，false 弹性云服务器不存在。
    
    **默认取值**：不涉及
  --pool.members.[N].name
    optional    string    body    **参数解释**：后端服务器名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.members.[N].protocol_port
    optional    integer    body    **参数解释**：后端服务器业务端口
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    >在开启端口透传的pool下创建member传该字段不生效，可不传该字段。
  --pool.members.[N].subnet_cidr_id
    optional    string    body    **参数解释**：后端服务器所在的子网ID，可以是子网的IPv4子网ID或IPv6子网ID。
    
    **约束限制**：
    - 该子网和关联的负载均衡器的子网必须在同一VPC下。
    - 若所属LB的IP类型后端转发特性已开启，则该字段可以不传，表示添加跨VPC的后端服务器。此时address必须为**私网IPv4**地址，所在的pool的协议必须为UDP/TCP/TLS/HTTP/HTTPS/QUIC/GRPC。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿设置为IPv6子网ID。](tag:dt)
  --pool.name
    optional    string    body    **参数解释**：后端服务器组的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool.project_id
    optional    string    body    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
    
    **默认取值**：不涉及
    
    > 该字段实际无效，最终使用url中的project_id。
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

执行 `hcloud ELB CreateMasterSlavePool/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateMasterSlavePool/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "pool": {
      "any_port_enable": true,
      "connection_drain": {
        "enable": true,
        "timeout": 0
      },
      "description": "string",
      "enterprise_project_id": "string",
      "healthmonitor": {
        "delay": 0,
        "domain_name": "string",
        "expected_codes": "string",
        "http_method": "string",
        "max_retries": 0,
        "max_retries_down": 0,
        "monitor_port": 0,
        "name": "string",
        "timeout": 0,
        "type": "string",
        "url_path": "string"
      },
      "ip_version": "string",
      "lb_algorithm": "string",
      "listener_id": "string",
      "loadbalancer_id": "string",
      "members": [
        {
          "address": "string",
          "admin_state_up": true,
          "name": "string",
          "protocol_port": 0,
          "role": "master",
          "subnet_cidr_id": "string"
        }
      ],
      "name": "string",
      "project_id": "string",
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
hcloud ELB CreateMasterSlavePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  pool.description
    string    **参数解释**：后端服务器组的描述信息。
    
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
    
    [不支持QUIC_CID。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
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
  pool.members.[N].name
    string    **参数解释**：后端服务器名称。
    
    **取值范围**：不涉及
  pool.members.[N].admin_state_up
    boolean    **参数解释**：后端服务器的管理状态。
    虽然创建、更新请求支持该字段，但实际取值决定于后端服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
    
    **取值范围**：true、false。
  pool.members.[N].subnet_cidr_id
    string    **参数解释**：后端服务器所在子网的IPv4子网ID或IPv6子网ID。
    若所属的LB的IP类型后端转发特性已开启，则该字段可以不传，表示添加IP类型的后端服务器。此时address必须为**私网IPv4**地址，所在的pool的协议必须为UDP/TCP/TLS/HTTP/HTTPS/QUIC/GRPC[/GRPCS](tag:not_open)。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6子网ID。](tag:dt)
  pool.members.[N].protocol_port
    integer    **参数解释**：后端服务器业务端口。
    
    >在开启端口透传的pool下创建member传该字段不生效，可不传该字段。
  pool.members.[N].address
    string    **参数解释**：后端服务器对应的IP地址。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  pool.members.[N].ip_version
    string    **参数解释**：当前后端服务器的IP地址版本，由后端系统自动根据传入的address字段确定。
    
    **取值范围**：v4、v6
  pool.members.[N].device_owner
    string    **参数解释**：设备所有者。
    
    **取值范围**：不涉及
    - 空，表示后端服务器未关联到ECS。
    - compute:{az_name}，表示关联到ECS，其中{az_name}表示ECS所在可用区名。
    - compute:subeni，表示辅助弹性网卡。
    
    不支持该字段，请勿使用。
  pool.members.[N].device_id
    string    **参数解释**：关联的ECS ID，为空表示后端服务器未关联到ECS。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  pool.members.[N].operating_status
    string    **参数解释**：后端服务器的健康状态。
    
    **取值范围**：不涉及
    - ONLINE：后端服务器正常。
    - NO_MONITOR：后端服务器所在的服务器组没有健康检查器。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机。
    - INITIAL：后端云服务器健康检查打开时的初始状态。
    - UNKNOWN: 后端云服务器组没有绑定监听器或者后端云服务器没有关联ECS等原因，后端云服务器健康检查结果未知。
  pool.members.[N].reason.reason_code
    string    **参数解释**：健康检查异常原因码。
    
    **取值范围**：
    - CONNECT_TIMEOUT: 负载均衡健康检查时向后端服务器建立连接超时。
    - CONNECT_REFUSED: 负载均衡健康检查时向后端服务器拒绝连接。
    - CONNECT_FAILED: 负载均衡健康检查时向后端服务器建立连接失败。
    - CONNECT_INTERRUPT: 负载均衡健康检查与后端服务器连接中断。
    - SSL_HANDSHAKE_ERROR: 负载均衡健康检查时与后端服务器SSL握手失败。
    - RECV_RESPONSE_FAILED: 负载均衡健康检查时从后端服务器接收响应失败。
    - RECV_RESPONSE_TIMEOUT: 负载均衡健康检查时从后端服务器接收响应超时。
    - SEND_REQUEST_FAILED: 负载均衡健康检查时向后端服务器发送请求失败。
    - SEND_REQUEST_TIMEOUT: 负载均衡健康检查时向后端服务器发送请求超时。
    - RESPONSE_FORMAT_ERROR: 负载均衡健康检查时从后端服务器接收响应格式错误。
    - RESPONSE_MISMATCH: 负载均衡健康检查时从后端服务器接收的响应码与预期配置返回码不一致。
  pool.members.[N].reason.expected_response
    string    **参数解释**：健康检查预期响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单值：单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
    - 列表：多个特定返回码，逗号分隔，最多支持5个返回码。例如:"200,202"或"0,1"。
    - 区间：一个返回码区间，区间内"-"分隔，区间之间逗号分隔，最多支持5个区间。例如"200-204,300-399"或"0-5,10-12,20-30"。
  pool.members.[N].reason.healthcheck_response
    string    **参数解释**：健康检查探测实际响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
  pool.members.[N].member_type
    string    **参数解释**：后端服务器的类型。
    
    **取值范围**：
    - ip：IP类型的member。
    - instance：关联到ECS的member。
  pool.members.[N].instance_id
    string    **参数解释**：member关联的实例ID。空表示member关联的实例为非真实设备 （如：IP类型的后端场景）。
    
    **取值范围**：不涉及
  pool.members.[N].role
    string    **参数解释**：后端服务器的主备状态。
    
    **取值范围**：不涉及
  pool.members.[N].status.[N].listener_id
    string    **参数解释**：后端服务器关联的监听器ID。
    
    **取值范围**：不涉及
  pool.members.[N].status.[N].operating_status
    string    **参数解释**：后端服务器的健康状态。
    
    **取值范围**：
    - ONLINE：后端服务器正常。
    - NO_MONITOR：后端服务器所在的服务器组没有健康检查器。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机或服务异常。
    - INITIAL：后端云服务器健康检查打开时的初始状态。
    - UNKNOWN: 后端云服务器组没有绑定监听器或者后端云服务器没有关联ECS等原因，后端云服务器健康检查结果未知。
  pool.name
    string    **参数解释**：后端服务器组的名称。
    
    **取值范围**：不涉及
  pool.project_id
    string    **参数解释**：后端服务器组所在的项目ID。
    
    **取值范围**：不涉及
  pool.protocol
    string    **参数解释**：后端服务器组的后端协议。
    
    **取值范围**：不涉及TCP、UDP、QUIC、TLS。
    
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
  pool.created_at
    string    **参数解释**：创建时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pool.updated_at
    string    **参数解释**：更新时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pool.vpc_id
    string    **参数解释**：后端服务器组关联的虚拟私有云的ID。
    
    **取值范围**：不涉及
  pool.type
    string    **参数解释**：后端服务器组的类型。
    
    **取值范围**：不涉及
    - instance：允许任意类型的后端，type指定为该类型时，vpc_id是必选字段。
    - ip：只能添加IP类型后端，type指定为该类型时，vpc_id不允许指定。
    - 空字符串（""）：允许任意类型的后端
  pool.enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  pool.healthmonitor.admin_state_up
    boolean    **参数解释**：健康检查的管理状态。
    
    **取值范围**：
    - true：表示开启健康检查。
    - false表示关闭健康检查。
  pool.healthmonitor.delay
    integer    **参数解释**：健康检查间隔。
    
    **取值范围**：1-50，单位：秒。
  pool.healthmonitor.domain_name
    string    **参数解释**：发送健康检查请求的域名。
    
    **取值范围**：以数字或字母开头，只能包含数字、字母、’-’、’.’。
  pool.healthmonitor.expected_codes
    string    **参数解释**：期望响应状态码。
    
    **取值范围**：
    - 单值：单个返回码，例如200。
    - 列表：多个特定返回码，例如200，202。
    - 区间：一个返回码区间，例如200-204。
  pool.healthmonitor.http_method
    string    **约束限制**：HTTP请求方法。
    
    **取值范围**：GET、HEAD、POST
  pool.healthmonitor.id
    string    **参数解释**：健康检查ID
    
    **取值范围**：不涉及
  pool.healthmonitor.max_retries
    integer    **参数解释**：健康检查连续成功多少次后，将后端服务器的健康检查状态由OFFLINE判定为ONLINE。
    
    **取值范围**：1-10
  pool.healthmonitor.max_retries_down
    integer    **参数解释**：健康检查连续失败多少次后，将后端服务器的健康检查状态由ONLINE判定为OFFLINE。
    
    **取值范围**：1-10
  pool.healthmonitor.monitor_port
    integer    **参数解释**：健康检查端口号。
    
    **取值范围**：1-65535
  pool.healthmonitor.name
    string    **参数解释**：健康检查名称。
    
    **取值范围**：不涉及
  pool.healthmonitor.timeout
    integer    **参数解释**：一次健康检查请求的超时时间。
    
    **取值范围**：不涉及
  pool.healthmonitor.type
    string    **参数解释**：健康检查请求协议。
    
    **取值范围**：TCP、UDP_CONNECT、HTTP、HTTPS。UDP_CONNECT即UDP协议。
  pool.healthmonitor.url_path
    string    **参数解释**：健康检查请求的请求路径。以"/"开头，默认为"/"。
    
    **取值范围**：支持使用字母、数字和短划线（-）、正斜线（/）、半角句号（.）、百分号（%）、半角问号（?）、井号（#）和and（&）以及扩展字符集_;~!()*[]@$^:',+
  pool.any_port_enable
    boolean    **参数解释**：后端是否开启全端口转发。开启后，后端服务器端口与前端监听器端口保持一致。关闭后，请求会转发给后端服务器protocol_port字段指定端口。取值：false 不开启，true 开启。
    
    **取值范围**：不涉及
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
  pool.public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "pool": {
    "any_port_enable": false,
    "connection_drain": null,
    "created_at": "2024-09-11T04:08:02Z",
    "description": "",
    "enterprise_project_id": "0",
    "healthmonitor": {
      "admin_state_up": true,
      "delay": 5,
      "domain_name": "",
      "expected_codes": "200",
      "http_method": "GET",
      "id": "bb84fcd5-a0bf-4516-b99c-d62274f1e28d",
      "max_retries": 10,
      "max_retries_down": 3,
      "monitor_port": null,
      "name": "",
      "timeout": 50,
      "type": "TCP",
      "url_path": "/"
    },
    "id": "060dac1a-a139-4628-9b27-eee5930f7104",
    "ip_version": "dualstack",
    "lb_algorithm": "ROUND_ROBIN",
    "listeners": [
      {
        "id": "0b11747a-b139-492f-9692-2df0b1c87193"
      }
    ],
    "loadbalancers": [
      {
        "id": "696b9e7b-910f-4fbd-8d17-f9cb49fd222c"
      }
    ],
    "members": [
      {
        "address": "192.168.255.56",
        "admin_state_up": false,
        "device_id": "",
        "device_owner": "",
        "id": "b9ceb848-9715-4500-9463-72033151ed9a",
        "instance_id": "",
        "ip_version": "v4",
        "member_type": "instance",
        "name": "",
        "operating_status": "OFFLINE",
        "protocol_port": 80,
        "reason": null,
        "role": "master",
        "status": [
          {
            "listener_id": "0b11747a-b139-492f-9692-2df0b1c87193",
            "operating_status": "OFFLINE"
          }
        ],
        "subnet_cidr_id": "b7e1fb40-74fd-4235-a83c-e0a07a9f2f44"
      },
      {
        "address": "192.168.255.56",
        "admin_state_up": false,
        "device_id": "",
        "device_owner": "",
        "id": "df025ce9-4a04-4249-9b9a-06e35c79436c",
        "instance_id": "",
        "ip_version": "v4",
        "member_type": "instance",
        "name": "",
        "operating_status": "UNKNOWN",
        "protocol_port": 81,
        "reason": null,
        "role": "slave",
        "status": [],
        "subnet_cidr_id": "b7e1fb40-74fd-4235-a83c-e0a07a9f2f44"
      }
    ],
    "name": "master-slave-pool",
    "project_id": "0c1503d710984bad92306faea3654dfd",
    "protocol": "TCP",
    "public_border_group": "center",
    "quic_cid_hash_strategy": null,
    "session_persistence": null,
    "type": "instance",
    "updated_at": "2024-09-11T04:08:02Z",
    "vpc_id": "aa8a8149-1ae2-4f22-b035-30046308f1ac"
  },
  "request_id": "2d974978-0733-404d-a21a-b29204f4803a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
