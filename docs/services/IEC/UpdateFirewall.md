# UpdateFirewall

更新网络ACL。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/firewalls/{{firewall_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --firewall_id
    required    string    path    网络ACL ID
  --firewall.name
    required    string    body    网络ACL名称。更新时name不能为空。
    
    中文字符、字母、数字、中划线和下划线组成，长度为1~64个字符
  --firewall.admin_state_up
    optional    boolean    body    网络ACL的使能开关。
    
    取值范围：true（开启），false（关闭）
  --firewall.description
    optional    string    body    网络ACL描述。
  --firewall.subnets.[N].id
    optional    string    body    子网ID。
  --firewall.subnets.[N].vpc_id
    optional    string    body    虚拟私有云ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC UpdateFirewall --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC UpdateFirewall --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "firewall": {
      "admin_state_up": true,
      "description": "test",
      "name": "test",
      "subnets": [
        {
          "id": "string",
          "vpc_id": "string"
        }
      ]
    }
  },
  "path": {
    "firewall_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC UpdateFirewall --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall.id
    string    网络ACL ID
  firewall.status
    string    网络ACL状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall": {
    "id": "ce1ce0c8-d714-11ea-a863-fa16408859a1",
    "status": "INACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
