# CreateHealthMonitor

创建健康检查。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/healthmonitors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --healthmonitor.delay
    required    integer    body    **参数解释**：健康检查间隔。
    
    **约束限制**：不涉及
    
    **取值范围**：1-50，单位：秒。
    
    **默认取值**：不涉及
  --healthmonitor.max_retries
    required    integer    body    **参数解释**：健康检查连续成功多少次后，将后端服务器的健康检查状态由OFFLINE判定为ONLINE。
    
    **约束限制**：不涉及
    
    **取值范围**：1-10
    
    **默认取值**：不涉及
  --healthmonitor.pool_id
    required    string    body    **参数解释**：健康检查所在的后端服务器组ID
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --healthmonitor.timeout
    required    integer    body    **参数解释**：一次健康检查请求的超时时间。建议该值小于delay的值。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --healthmonitor.type
    required    string    body    **参数解释**：健康检查请求协议。
    
    **约束限制**：
    - 若pool的protocol为QUIC，则type只能是UDP_CONNECT。
    - 若pool的protocol为UDP，则type只能UDP_CONNECT。
    - 若pool的protocol为TCP，则type可以是TCP、HTTP、HTTPS。
    - 若pool的protocol为IP，则type可以是TCP、HTTP、HTTPS。
    - 若pool的protocol为HTTP，则type可以是TCP、HTTP、HTTPS、TLS、GRPC[、GRPCS](tag:not_open)。
    - 若pool的protocol为HTTPS，则type可以是TCP、HTTP、HTTPS、TLS、GRPC[、GRPCS](tag:not_open)。
    - 若pool的protocol为GRPC，则type可以是TCP、HTTP、HTTPS、TLS、GRPC[、GRPCS](tag:not_open)。
    [- 若pool的protocol为GRPCS，则type可以是TCP、HTTP、HTTPS、TLS、GRPC、GRPCS。](tag:not_open)
    - 若pool的protocol为TLS，则type可以是TCP、HTTP、HTTPS、TLS、GRPC[、GRPCS](tag:not_open)。
    [- 不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    **取值范围**：TCP、UDP_CONNECT、HTTP、HTTPS、TLS、GRPC[和GRPCS](tag:not_open)。UDP_CONNECT即UDP协议。
    
    **默认取值**：不涉及
    
    [荷兰region不支持QUIC。](tag:dt)
  --healthmonitor.admin_state_up
    optional    boolean    body    **参数解释**：健康检查的管理状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：表示开启健康检查。
    - false表示关闭健康检查。
    
    **默认取值**：true
  --healthmonitor.domain_name
    optional    string    body    **参数解释**：发送健康检查请求的域名。
    
    **约束限制**：当type为HTTP/HTTPS时生效。
    
    **取值范围**：以数字或字母开头，只能包含数字、字母、’-’、’.’。
    
    **默认取值**：默认为空，表示使用负载均衡器的vip作为http请求的目的地址。
  --healthmonitor.expected_codes
    optional    string    body    **参数解释**：期望响应状态码。
    
    **约束限制**：该字段仅在HTTP/HTTPS/GRPC协议下有效，其他协议可以设置但不会生效。
    
    **取值范围**：
    - 单值：单个返回码，例如200。
    - 列表：多个特定返回码，例如200，202。
    - 区间：一个返回码区间，例如200-204。
    
    **默认取值**：若健康检查type为GRPC，则默认值为0，其他为200。
  --healthmonitor.http_method
    optional    string    body    **参数解释**：HTTP请求方法。
    
    **约束限制**：当type为HTTP/HTTPS时生效。
    
    **取值范围**：GET、HEAD、POST。
    
    **默认取值**：GET
  --healthmonitor.max_retries_down
    optional    integer    body    **参数解释**：健康检查连续失败多少次后，将后端服务器的健康检查状态由ONLINE判定为OFFLINE。
    
    **约束限制**：不涉及
    
    **取值范围**：1-10
    
    **默认取值**：3
  --healthmonitor.monitor_port
    optional    integer    body    **参数解释**：健康检查端口号。
    
    **约束限制**：
    - 当绑定的pool开启了端口透传功能时，该字段为必填。
    - 当pool协议为IP时，monitor_port必须指定为非0值。
    
    **取值范围**：1-65535和null，传null表示使用后端服务器端口号。
    
    **默认取值**：null
  --healthmonitor.name
    optional    string    body    **参数解释**：健康检查名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --healthmonitor.project_id
    optional    string    body    **参数解释**：健康检查所在的项目ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --healthmonitor.url_path
    optional    string    body    **参数解释**：健康检查请求的请求路径。以"/"开头，默认为"/"。
    
    **约束限制**：当type为HTTP/HTTPS时生效。
    
    **取值范围**：支持使用字母、数字和短划线（-）、正斜线（/）、半角句号（.）、百分号（%）、半角问号（?）、井号（#）和and（&）以及扩展字符集_;~!()*[]@$^:',+
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB CreateHealthMonitor/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateHealthMonitor/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "healthmonitor": {
      "admin_state_up": true,
      "delay": 1,
      "domain_name": "value",
      "expected_codes": "value",
      "http_method": "value",
      "max_retries": 1,
      "max_retries_down": 1,
      "monitor_port": 1,
      "name": "value",
      "pool_id": "value",
      "project_id": "value",
      "timeout": 1,
      "type": "value",
      "url_path": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateHealthMonitor/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  healthmonitor.admin_state_up
    boolean    健康检查的管理状态。
    
    **取值范围**：
    - true：表示开启健康检查。
    - false表示关闭健康检查。
  healthmonitor.delay
    integer    **参数解释**：健康检查间隔。
    
    **取值范围**：1-50，单位：秒。
  healthmonitor.domain_name
    string    **参数解释**：发送健康检查请求的域名。
    
    **取值范围**：以数字或字母开头，只能包含数字、字母、’-’、’.’。
  healthmonitor.expected_codes
    string    **参数解释**：期望响应状态码。
    
    **取值范围**：
    - 单值：单个返回码，例如200。
    - 列表：多个特定返回码，例如200，202。
    - 区间：一个返回码区间，例如200-204。
  healthmonitor.http_method
    string    **参数解释**：HTTP请求方法。
    
    **取值范围**：GET、HEAD、POST
  healthmonitor.id
    string    **参数解释**：健康检查ID。
    
    **取值范围**：不涉及
  healthmonitor.max_retries
    integer    **参数解释**：健康检查连续成功多少次后，将后端服务器的健康检查状态由OFFLINE判定为ONLINE。
    
    **取值范围**：1-10
  healthmonitor.max_retries_down
    integer    **参数解释**：健康检查连续失败多少次后，将后端服务器的健康检查状态由ONLINE判定为OFFLINE。
    
    **取值范围**：1-10
  healthmonitor.monitor_port
    integer    **参数解释**：健康检查端口号。
    
    **取值范围**：1-65535和null，传null表示使用后端服务器端口号。
  healthmonitor.name
    string    **参数解释**：健康检查名称。
    
    **取值范围**：不涉及
  healthmonitor.pools.[N].id
    string    **参数解释**：后端服务器组ID。
    
    **取值范围**：不涉及
  healthmonitor.project_id
    string    **参数解释**：健康检查所在的项目ID。
    
    **取值范围**：不涉及
  healthmonitor.timeout
    integer    **参数解释**：一次健康检查请求的超时时间。
    
    **取值范围**：不涉及
  healthmonitor.type
    string    **参数解释**： 健康检查请求协议。
    
    **取值范围**：TCP、UDP_CONNECT、HTTP、HTTPS、TLS、GRPC[和GRPCS](tag:not_open)。UDP_CONNECT即UDP协议。
  healthmonitor.url_path
    string    **参数解释**：健康检查请求的请求路径。以"/"开头，默认为"/"。
    
    **取值范围**：支持使用字母、数字和短划线（-）、正斜线（/）、半角句号（.）、百分号（%）、半角问号（?）、井号（#）和and（&）以及扩展字符集_;~!()*[]@$^:',+
  healthmonitor.created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,srg,fcs,dt,hk_tm)
  healthmonitor.updated_at
    string    **参数解释**： 更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,srg,fcs,dt,hk_tm)
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "healthmonitor": {
    "admin_state_up": true,
    "created_at": "2024-08-08T09:00:34Z",
    "delay": 5,
    "domain_name": null,
    "expected_codes": "200",
    "http_method": "HEAD",
    "id": "00b42a6a-0a16-47af-be4e-dc821fc316a3",
    "max_retries": 1,
    "max_retries_down": 1,
    "monitor_port": null,
    "name": "elbv3_l2_2024_08_08_16_55_06",
    "pools": [
      {
        "id": "c73600be-e3af-4d9f-bec2-f7c4ccf84b33"
      }
    ],
    "project_id": "0c1503d710984bad92306faea3654dfd",
    "timeout": 1,
    "type": "HTTP",
    "updated_at": "2024-08-08T09:00:34Z",
    "url_path": "/"
  },
  "request_id": "0e837340-f1bd-4037-8f61-9923d0f0b19e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
