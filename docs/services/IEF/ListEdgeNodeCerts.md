# ListEdgeNodeCerts

查询边缘节点上的应用证书和设备证书。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/nodes/{{node_id}}/certs`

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
    required    string    path    节点ID
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

1. 执行 `hcloud IEF ListEdgeNodeCerts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListEdgeNodeCerts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud IEF ListEdgeNodeCerts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    节点上已关联的应用证书和设备证书的数目
  node_certs.[N].id
    string    证书id
  node_certs.[N].name
    string    证书名称
  node_certs.[N].description
    string    证书的描述
  node_certs.[N].created_at
    string    证书的创建时间
  node_certs.[N].node_id
    string    节点id
  node_certs.[N].type
    string    证书类型，包含：
    - system：创建节点时会默认创建一套系统证书
    - application：应用证书
    - device：设备证书
  node_certs.[N].serial_num
    string    证书序列号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "node_certs": [
    {
      "created_at": "2020-03-31T14:52:25.405025+08:00",
      "description": "test device cert",
      "id": "104344d9-3e76-4ddc-8a90-ac601d812251",
      "name": "device-cert",
      "node_id": "f66bfc52-db62-4701-b93d-50843262cbfb",
      "serial_num": null,
      "type": "device"
    },
    {
      "created_at": "2020-03-31T07:32:36.992162+08:00",
      "description": "",
      "id": "54c66dbf-d0e9-4c25-8843-146199e434ea",
      "name": "sys-cert",
      "node_id": "f66bfc52-db62-4701-b93d-50843262cbfb",
      "serial_num": "",
      "type": "system"
    },
    {
      "created_at": "2020-03-31T14:50:28.544569+08:00",
      "description": "test application cert",
      "id": "65e8cb68-5b5d-4777-984c-94d16b39753a",
      "name": "app-cert",
      "node_id": "f66bfc52-db62-4701-b93d-50843262cbfb",
      "serial_num": null,
      "type": "application"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
