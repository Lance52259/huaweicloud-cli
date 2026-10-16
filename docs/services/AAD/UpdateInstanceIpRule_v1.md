# UpdateInstanceIpRule

修改高防实例转发配置的源站IP

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`PUT /v1/aad/instances/{{instance_id}}/{{ip}}/rules/{{rule_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例Id
  --ip
    required    string    path    单个 IP
  --rule_id
    required    string    path    规则ID
  --forward_port
    optional    integer    body    转发端口
  --forward_protocol
    optional    string    body    转发协议，tcp或udp
  --source_ip
    optional    string    body    源站IP，多个IP用逗号隔开，限制20个IP
  --source_port
    optional    integer    body    源站端口
```

## 请求示例

1. 执行 `hcloud AAD UpdateInstanceIpRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpdateInstanceIpRule/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "forward_port": 1,
    "forward_protocol": "value",
    "source_ip": "value",
    "source_port": 1
  },
  "path": {
    "instance_id": "value",
    "ip": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud AAD UpdateInstanceIpRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
