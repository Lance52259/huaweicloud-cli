# CreateEdgeGroupCert

创建边缘节点组证书。边缘节点组证书.tar.gz文件仅在调用该API时提供压缩包下载，请及时下载证书文件

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/groups/{{group_id}}/certs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --group_id
    required    string    path    边缘节点组ID
  --description
    optional    string    body    证书描述。最大长度为255个字符
  --name
    optional    string    body    证书名称。只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  --type
    optional    string    body    证书类型，支持填写： - system：创建节点时会默认创建一套系统证书 - application：应用证书 - device：设备证书
```

## 请求示例

1. 执行 `hcloud IEF CreateEdgeGroupCert --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateEdgeGroupCert --skeleton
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
    "group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IEF CreateEdgeGroupCert --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    证书ID
  name
    string    证书名称
  description
    string    证书描述
  created_at
    string    创建时间
  updated_at
    string    更新时间
  group_id
    string    证书绑定的边缘节点组ID
  is_deleted
    boolean    证书是否处于删除中
  project_id
    string    证书所属账号的项目ID
  type
    string    证书类型，包含： - system：创建节点时会默认创建一套系统证书 - application：应用证书 - device：设备证书
  serial_num
    string    证书序列号
  ca
    string    根证书
  certificate
    string    证书
  private_key
    string    私钥
  package
    string    将证书文件certificate/ca/private_key打成.tar.gz包后用base64编码的字符串。 使用时请使用base64解码成.tar.gz包。
  cert_remaining_valid_time
    integer    证书有效期持续时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "ca": "xxx",
  "cert_remaining_valid_time": 3652,
  "certificate": "xxx",
  "created_at": "2022-11-01 13:42:01.184150966 +0000 UTC",
  "description": "",
  "group_id": "e4f9c0d6-e1d7-41d5-a108-f38aa8372ffd",
  "id": "842cda53-4cb4-4a47-9f5e-1c50fdcfcdc4",
  "is_deleted": false,
  "name": "aa",
  "package": "xxx",
  "private_key": "xxx",
  "project_id": "pid",
  "serial_num": "",
  "type": "application",
  "updated_at": "2022-11-01 13:42:01.184150966 +0000 UTC"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
