# DeleteSubnet

根据子网的ID，删除子网。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`DELETE /v1/subnets/{{subnet_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --subnet_id
    required    string    path    子网ID。
```

## 请求示例

```bash
hcloud IEC DeleteSubnet --cli-profile=profileName --subnet_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
