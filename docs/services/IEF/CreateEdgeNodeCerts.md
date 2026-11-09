# CreateEdgeNodeCerts

创建边缘节点上的应用证书和设备证书。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/nodes/{{node_id}}/certs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --node_id
    required    string    path    边缘节点ID
  --name
    required    string    body    证书名称
  --type
    required    string    body    证书类型，包含：
    - application：应用证书
    - device：设备证书
  --description
    optional    string    body    证书描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF CreateEdgeNodeCerts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateEdgeNodeCerts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "type": "string"
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF CreateEdgeNodeCerts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    证书id
  name
    string    证书名称
  description
    string    证书的描述
  created_at
    string    证书的创建时间
  node_id
    string    节点id
  type
    string    证书类型，包含：
    - system：创建节点时会默认创建一套系统证书
    - application：应用证书
    - device：设备证书
  serial_num
    string    证书序列号
  ca
    string    根证书
  certificate
    string    证书
  private_key
    string    私钥
  package
    string    将证书文件certificate/ca/private_key打成.tar.gz包后用base64编码的字符串。
    使用时请使用base64解码成.tar.gz包。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "ca": "",
  "certificate": "",
  "created_at": "2020-09-22T17:55:41.577635881Z",
  "description": "",
  "id": "243931b3-2651-4147-becc-d4215c8c2296",
  "name": "app-cert",
  "node_id": "9ebd8efb-9fdd-44a1-abda-9cdbc287a867",
  "package": "",
  "private_key": "",
  "serial_num": "",
  "type": "application"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
