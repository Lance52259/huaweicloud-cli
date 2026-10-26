# DeleteVpcPeering

删除对等连接。
可以在在本端或对端任何一端删除对等连接。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`DELETE /v2.0/vpc/peerings/{{peering_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --peering_id
    required    string    path    对等连接ID
```

## 请求示例

```bash
hcloud VPC DeleteVpcPeering/v2 --cli-profile=profileName --peering_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
