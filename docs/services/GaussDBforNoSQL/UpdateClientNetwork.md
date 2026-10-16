# UpdateClientNetwork

修改副本集跨网段访问配置

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/client-network`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例Id，可以调用[5.3.3 查询实例列表和详情](x-wc://file=zh-cn_topic_0000001397299481.xml)接口获取。如果未申请实例，可以调用[5.3.1 创建实例](x-wc://file=zh-cn_topic_0000001397139461.xml)接口创建。
  --client_network_ranges.[N]
    required    array<string>    body    客户端所在网段。
    
    - 跨网段访问配置只有在客户端与副本集实例部署在不同网段的情况下才需要配置，例如访问副本集的客户端所在网段为192.168.0.0/16，副本集所在的网段为172.16.0.0/24，则需要添加跨网段配置192.168.0.0/16才能正常访问。
    
    - 例如配置的源端网段为192.168.0.0/xx，则xx的输入值必须在8到32之间。
    
    - 源端ECS连接实例的前提是与实例节点网络通信正常，如果网络不通，可以参考对等连接进行相关配置。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL UpdateClientNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL UpdateClientNetwork --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "client_network_ranges": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL UpdateClientNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "4008c8914b624785a02ab7966d4d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
