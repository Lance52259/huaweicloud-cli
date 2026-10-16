# ListInstanceIpRule

查询高防实例IP的转发规则列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/aad/instances/{{instance_id}}/{{ip}}/rules`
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
  --limit
    optional    integer    query    限制条数
  --offset
    optional    integer    query    偏移量
```

## 请求示例

1. 执行 `hcloud AAD ListInstanceIpRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ListInstanceIpRule/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "ip": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud AAD ListInstanceIpRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    转发规则总数
  rules.[N].rule_id
    string    转发规则名ID
  rules.[N].forward_protocol
    string    转发协议，tcp或udp
  rules.[N].forward_port
    integer    转发端口
  rules.[N].source_port
    integer    源站端口
  rules.[N].lb_method
    string    LVS转发规则
  rules.[N].source_ip
    string    源站IP，多个IP用逗号隔开，限制20个IP
  rules.[N].status
    integer    源站状态 1 正常，2 异常
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "forward_port": 31,
      "forward_protocol": "tcp",
      "lb_method": "rr",
      "rule_id": "81c8XXXX-XXXX-XXXX-XXXX11c9",
      "source_ip": "4.0.1.1",
      "source_port": 31,
      "status": 1
    },
    {
      "forward_port": 61,
      "forward_protocol": "tcp",
      "lb_method": "rr",
      "rule_id": "ea86XXXX-XXXX-XXXX-XXXXfa13",
      "source_ip": "6.0.1.1",
      "source_port": 61,
      "status": 1
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
