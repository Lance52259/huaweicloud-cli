# ListCerts

该接口用于查询证书列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/certs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待查询的集群ID。
  --certsType
    optional    string    query    证书类型。defaultCerts为默认证书类型，不指定查询证书类型默认查找自定义证书列表。
  --limit
    optional    string    query    指定查询个数，默认值为10，即一次查询10个证书信息。
  --offset
    optional    string    query    指定查询起始值，默认值为1，即从第1个证书开始查询。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS ListCerts/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS ListCerts/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "certsType": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS ListCerts/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certsRecords.[N].id
    string    证书记录ID。
  certsRecords.[N].status
    string    证书状态。
  certsRecords.[N].fileLocation
    string    证书记录文件位置。
  certsRecords.[N].fileName
    string    证书记录文件名称。
  certsRecords.[N].updateAt
    string    证书记录更新时间。
  totalSize
    integer    证书记录数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certsRecords": [
    {
      "column": "证书描述",
      "desc": "云搜索服务(CSS)elasticsearch集群的默认CA证书。客户端连接Https安全服务端时，用来信任服务端。",
      "fileLocation": "/rds/datastore/logstash/v7.10.0/package/logstash-7.10.0/extend/",
      "fileName": "certs",
      "status": "available"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
