# UpdateAutopilotClusterEip

该API用于通过集群ID绑定、解绑集群公网apiserver地址
>集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/mastereip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --spec.action
    optional    string    body    **参数解释**：
    绑定或解绑动作
    **约束限制**：
    不涉及
    **取值范围**：
    - bind：绑定
    - unbind：解绑
    **默认取值**：
    不涉及
  --spec.bandwidth
    optional    string    body    **参数解释**：
    带宽(字段已失效，暂不推荐使用)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.elasticIp
    optional    string    body    **参数解释**：
    弹性网卡IP(字段已失效，暂不推荐使用)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.spec.id
    optional    string    body    **参数解释**：
    弹性网卡ID，绑定时必选，解绑时该字段无效
    > 获取方式:在控制台的“服务列表”中，单击“网络 > 弹性公网IP EIP”，单击弹性公网IP，在详情页的“基本信息”页签下找到“ID”字段复制即可。
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE UpdateAutopilotClusterEip/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpdateAutopilotClusterEip/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "spec": {
      "action": "value",
      "bandwidth": "value",
      "elasticIp": "value",
      "spec": {
        "id": "value"
      }
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE UpdateAutopilotClusterEip/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metadata.uid
    string    **参数解释**：
    唯一id标识
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.name
    string    **参数解释**：
    资源名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.labels.{*}
    string    **参数解释**：
    资源标签，key/value对格式，接口保留字段，填写不会生效
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.annotations.{*}
    string    **参数解释**：
    资源注解，由key/value组成
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.updateTimestamp
    string    **参数解释**：
    更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.creationTimestamp
    string    **参数解释**：
    创建时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.action
    string    **参数解释**：
    绑定动作
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.spec.id
    string    **参数解释**：
    弹性网卡ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.spec.eip.bandwidth.size
    integer    **参数解释**：
    带宽大小
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.spec.eip.bandwidth.sharetype
    string    **参数解释**：
    带宽类型
    **约束限制**：
    不涉及
    **取值范围**：
    - PER：独享带宽，支持对单个EIP进行限速，且该EIP仅能被一个云资源（弹性云服务器、NAT网关、弹性负载均衡等）使用
    - WHOLE：共享带宽，支持对多个EIP集中限速，支持添加多个按需计费的EIP
    
    **默认取值**：
    不涉及
  spec.spec.IsDynamic
    boolean    **参数解释**：
    是否动态创建
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.elasticIp
    string    **参数解释**：
    弹性公网IP
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.privateEndpoint
    string    **参数解释**：
    集群访问的PrivateIP(HA集群返回VIP)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.publicEndpoint
    string    **参数解释**：
    集群访问的PublicIP
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {},
  "spec": {
    "action": "bind",
    "elasticIp": "8.8.8.8",
    "spec": {
      "IsDynamic": false,
      "eip": {
        "bandwidth": {
          "sharetype": "PER",
          "size": 5
        }
      },
      "id": "a757a69e-f920-455a-b1ba-d7a22db0fd50"
    }
  },
  "status": {
    "privateEndpoint": "https://192.168.3.238:5443",
    "publicEndpoint": "https://8.8.8.8:5443"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
