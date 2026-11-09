# CreateReinstallCmd

生成边缘节点重新安装命令，命令有效时间30分钟，超过后需要重新生成

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/reinstall`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --enable_tpm
    optional    boolean    query    是否启用TPM
  --device_secret
    optional    string    body    边缘节点设备密钥，如果不输入则平台随机生成
  --verify_code
    optional    string    body    边缘节点注册使用的验证码，如果不输入则平台随机生成。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge CreateReinstallCmd/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateReinstallCmd/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "device_secret": "3b935a250c50dc2c6d481d048cefdc3c",
    "verify_code": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0"
  },
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  },
  "query": {
    "enable_tpm": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge CreateReinstallCmd/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cmd
    string    标准版节点安装/升级命令
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cmd": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
