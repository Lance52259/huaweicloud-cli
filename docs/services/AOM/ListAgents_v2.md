# ListAgents

该接口用于查询集群主机或用户自定义主机安装的ICAgent信息。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/{{cluster_id}}/{{namespace}}/agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    - 查询集群主机时，填写集群id。
    - 查询用户自定义主机时，填写“APM”。
  --namespace
    required    string    path    - 查询集群主机时，填写命名空间。
    - 查询用户自定义主机时，填写“APM”。
```

## 请求示例

```bash
hcloud AOM ListAgents/v2 --cli-profile=profileName --project_id=value --cluster_id=value --namespace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "agentId": "7b****93-7**1-4**e-8**b-3d****35**84",
    "customHostTag": null,
    "devCloudId": "",
    "dotnetProbeVersion": "",
    "enterprise_project_id": "d64fbcc8-c296-4a6f-8988-6850dfb08b47",
    "extendInfo": null,
    "ip": "10.**.**.13",
    "lastModified": "1700577655170",
    "nodeName": "aom-docker-75079-iul66",
    "osType": "linux",
    "phpProbeVersion": "",
    "pinpointStatus": "",
    "pinpointVersion": "1.0.29",
    "reserved": "{\"cpu_used\":\"1.5\",\"goroutine_used\":9507,\"mem_used\":\"181556\",\"net_used\":0.1923828125}",
    "status": "running",
    "updateTime": "1701141177267",
    "version": "5.13.110.52"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
