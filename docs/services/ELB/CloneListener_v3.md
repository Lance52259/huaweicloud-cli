# CloneListener

复制已有的监听器到同VPC内的负载均衡器。
- 仅支持同VPC实例间使用监听器复制功能。
- 不支持网关型LB下监听器进行复制，也不支持复制到网关型LB下。
- 仅同类型实例之间可以使用监听器复制功能。
- 对复制的源监听器有如下限制：后端服务器总数不能超过1000；转发策略总数不能超过100。
- 源监听器所在负载均衡器和目的监听器所在负载均衡器不能处于冻结、迁移状态。
- 源监听器中若配置quic_config，复制后为null。
- 七层转发策略配置为重定向到监听器，该转发策略不会进行复制。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/listeners/{{listener_id}}/clone`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --listener_id
    required    string    path    **参数解释**：被复制监听器ID（UUID）。
    
    **约束限制**：不涉及
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
  --target_listener_params.[N].loadbalancer_id
    required    string    body    **参数解释**：新监听器所在的负载均衡器ID（UUID）。
    **约束限制**：
    - 不支持复制到网关型负载均衡器。
    - 目的负载均衡器类型需要支持源监听器协议。源监听器协议为HTTP、HTTPS，目的负载均衡器需要为应用型负载均衡器；源监听器协议为TCP、UDP、TLS，目的负载均衡器需要为网络型负载均衡器。
    - 只支持共享型负载均衡器复制到共享型负载均衡器，独享型负载均衡器复制到独享型负载均衡器。
    - 源监听器的负载均衡器启用IP类型后端转发，目的负载均衡器也需要启动IP类型后端转发功能。
    - 源监听器协议为TLS，目的负载均衡器需要支持创建TLS协议监听器。
    **取值范围**：标准的UUID格式，长度为36个字符。
    **默认取值**：不涉及
  --target_listener_params.[N].name
    optional    string    body    **参数解释**：新监听器的名称。
    **约束限制**：不涉及
    **取值范围**：[0-255]个字符，传入空字符串则取默认值。
    **默认取值**：原监听器名称+ “-copy”。
  --target_listener_params.[N].port_ranges.[N].end_port
    optional    integer    body    **参数解释**：结束端口。
    
    **约束限制**：大于等于起始端口。
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  --target_listener_params.[N].port_ranges.[N].start_port
    optional    integer    body    **参数解释**：起始端口。
    
    **约束限制**：不涉及
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  --target_listener_params.[N].protocol_port
    optional    integer    body    **参数解释**：新监听器的监听端口。
    **约束限制**：
    - 不能与目的负载均衡器下已有监听器监听端口重复。
    - 0表示开启监听端口范围的能力，此时port_ranges为必填字段。
    - 共享型负载均衡器上的HTTP和TERMINATED_HTTPS监听器不支持设置21端口。
    **取值范围**：0-65535
    **默认取值**：不涉及
  --target_listener_params.[N].reuse_pool
    optional    boolean    body    **参数解释**：新监听器是否复用或复制源监听器的后端服务器组和后端服务器的标识。
    - 复用：目的监听器将会直接使用源监听器的后端服务器组。
    - 复制：系统将会根据原有配置创建新的后端服务器组，然后将其关联到目的监听器使用。
    **约束限制**：
    - 配置为true时，需要开启后端服务器组多挂实例功能。
    - 只在独享型场景复制、同VPC场景可配。
    **取值范围**：
    - true：复用源监听器的后端服务器组。
    - false：复制源监听器的后端服务器组。
    **默认取值**：false
  --target_listener_params.[N].subnet_mapping_list.[N].dst_subnet_cidr_id
    optional    string    body    **参数解释**：新监听器下后端服务器需要绑定的VPC子网ID。
    
    **约束限制**：该VPC子网ID需要存在，且与源子网网段相同。
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
  --target_listener_params.[N].subnet_mapping_list.[N].subnet_cidr_id
    optional    string    body    **参数解释**：源监听器下后端服务器所在VPC的子网ID。
    
    **约束限制**：不涉及
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB CloneListener/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CloneListener/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "target_listener_params": [
      {
        "loadbalancer_id": "string",
        "name": "listener_TCP_80-copy",
        "port_ranges": [
          {
            "end_port": 0,
            "start_port": 0
          }
        ],
        "protocol_port": 80,
        "reuse_pool": false,
        "subnet_mapping_list": [
          {
            "dst_subnet_cidr_id": "00fb0ddb-30ba-4917-997d-50ab9e18225c",
            "subnet_cidr_id": "c1a7fe37-6587-4b14-927e-a848d2ea8c28"
          }
        ]
      }
    ]
  },
  "path": {
    "listener_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB CloneListener/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  listener_list.[N].id
    string    **参数解释**：新监听器ID。
    **取值范围**：标准的UUID格式，长度为36个字符。
  listener_list.[N].loadbalancer_id
    string    **参数解释**：目的负载均衡器ID。
    **取值范围**：标准的UUID格式，长度为36个字符。
  listener_list.[N].protocol_port
    integer    **参数解释**：新监听器监听端口。
    **取值范围**：1-65535
  listener_list.[N].port_ranges.[N].start_port
    integer    **参数解释**：起始端口。
    **取值范围**：1-65535
  listener_list.[N].port_ranges.[N].end_port
    integer    **参数解释**：结束端口。
    **取值范围**：1-65535
  request_id
    string    **参数解释**：请求的ID 。
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  job_id
    string    **参数解释**：监听器复制任务的ID，任务详情可通过GET /v3/{project_id}/elb/jobs/{job_id}进行查询。
    **取值范围**：标准的UUID格式，长度为36个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "aa132002-c0a8-473b-82b4-69fd2d6f87d2",
  "listener_list": [
    {
      "id": "81fdfab0-35c0-476e-96df-e00797076843",
      "loadbalancer_id": "fb624475-734a-470a-85ed-bd8828bae924",
      "port_ranges": null,
      "protocol_port": 425
    }
  ],
  "request_id": "11750ade-148f-4498-bd7a-e07190a1f5fe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
