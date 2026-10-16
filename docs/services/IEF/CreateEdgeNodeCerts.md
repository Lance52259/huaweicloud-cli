# CreateEdgeNodeCerts

创建边缘节点上的应用证书和设备证书。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/nodes/{{node_id}}/certs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IEF CreateEdgeNodeCerts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateEdgeNodeCerts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IEF CreateEdgeNodeCerts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
