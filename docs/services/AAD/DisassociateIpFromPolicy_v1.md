# DisassociateIpFromPolicy

策略解绑防护对象

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/cnad/policies/{{policy_id}}/unbind`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_id
    required    string    path    策略id
  --id_list.[N]
    required    array<string>    body    防护ip的id列表
  --package_id
    required    string    body    实例id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD DisassociateIpFromPolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD DisassociateIpFromPolicy/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "id_list": [
      {}
    ],
    "package_id": "634f346e-a291-4124-a6be-ac57e6152463"
  },
  "path": {
    "policy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD DisassociateIpFromPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
