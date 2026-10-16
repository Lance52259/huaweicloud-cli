# SetSecurityGroup

配置安全组

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/nics/{{nic_id}}/securitygroup`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --nic_id
    required    string    path    网卡ID。
  --server_id
    required    string    path    弹性云服务器ID。
  --cloudInfraId
    optional    string    body    云资源池ID。
  --enableSecurityGroup
    optional    boolean    body    安全组开关。
  --fcSGId
    optional    string    body    FusionCompute安全组ID。
  --securityGroupId
    optional    string    body    安全组ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS SetSecurityGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS SetSecurityGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloudInfraId": "value",
    "enableSecurityGroup": true,
    "fcSGId": "value",
    "securityGroupId": "value"
  },
  "path": {
    "nic_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS SetSecurityGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  taskId
    string    配置安全组返回的taskID。
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "taskId": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
