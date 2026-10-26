# DeleteVpc

根据虚拟机私有云的ID，删除对应的虚拟私有云。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`DELETE /v1/vpcs/{{vpc_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --vpc_id
    required    string    path    虚拟私有云ID。
```

## 请求示例

```bash
hcloud IEC DeleteVpc --cli-profile=profileName --vpc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
