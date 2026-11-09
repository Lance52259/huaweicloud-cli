# UpdateInstanceIpRule

修改高防实例转发配置的源站IP

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`PUT /v1/aad/instances/{{instance_id}}/{{ip}}/rules/{{rule_id}}`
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

1. **获取操作参数JSON骨架**

执行 `hcloud AAD UpdateInstanceIpRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpdateInstanceIpRule/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "forward_port": "8888",
    "forward_protocol": "tcp",
    "source_ip": "1.1.1.1,2.2.2.2",
    "source_port": "8888"
  },
  "path": {
    "instance_id": "value",
    "ip": "value",
    "rule_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD UpdateInstanceIpRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
