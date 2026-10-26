# RestorePtrRecord

将弹性公网IP的反向解析记录恢复为默认值。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`PATCH 03 /v2/reverse/floatingips/{{region}}:{{floatingip_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --floatingip_id
    required    string    path    弹性公网IP（EIP）的ID。
  --region
    required    string    path    域名所属的区域。
  --ptrdname
    required    object    body    反向解析记录对应的域名。  此处值为null。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DNS RestorePtrRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS RestorePtrRecord --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ptrdname": "value"
  },
  "path": {
    "floatingip_id": "value",
    "region": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DNS RestorePtrRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
