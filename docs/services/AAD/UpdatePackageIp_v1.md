# UpdatePackageIp

更新实例绑定的全量防护对象

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/cnad/packages/{{package_id}}/protected-ips`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --package_id
    required    string    path    实例id
  --protected_ip_list.[N].id
    required    string    body    防护ip的id
  --protected_ip_list.[N].ip
    required    string    body    防护ip
  --protected_ip_list.[N].type
    required    string    body    类型。VPN：VPN；NAT：NAT；VIP：VIP；CCI：CCI；EIP：弹性公网IP；ELB：弹性负载均衡；REROUTING_IP：REROUTING_IP；SubEni：SubEni；NetInterFace：NetInterFace；
  --protected_ip_list.[N].name
    optional    string    body    名字
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD UpdatePackageIp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpdatePackageIp/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "protected_ip_list": [
      {
        "id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a",
        "ip": "1.1.1.1",
        "name": "name",
        "type": "ELB"
      }
    ]
  },
  "path": {
    "package_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD UpdatePackageIp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
