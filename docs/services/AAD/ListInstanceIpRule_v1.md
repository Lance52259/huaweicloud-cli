# ListInstanceIpRule

查询高防实例IP的转发规则列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/aad/instances/{{instance_id}}/{{ip}}/rules`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AAD ListInstanceIpRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ListInstanceIpRule/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD ListInstanceIpRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
