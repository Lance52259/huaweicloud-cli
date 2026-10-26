# ListEdgeGroupCerts

查询边缘节点组证书列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/groups/{{group_id}}/certs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --group_id
    required    string    path    边缘节点组ID
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF ListEdgeGroupCerts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListEdgeGroupCerts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF ListEdgeGroupCerts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "groupcerts": [
    {
      "ca": "",
      "cert_remaining_valid_time": 3584,
      "certificate": "",
      "created_at": "2022-08-25 11:04:47.211793039 +0000 UTC",
      "description": "",
      "group_id": "e4f9c0d6-e1d7-41d5-a108-f38aa8372ffd",
      "id": "d84da122-9dce-4deb-9959-8bb9d73e0ab5",
      "is_deleted": false,
      "name": "group1",
      "package": "",
      "private_key": "",
      "project_id": "ed202955e111444e8ced21a1bd75fc59",
      "serial_num": "",
      "type": "application",
      "updated_at": "2022-08-25 11:04:47.211793039 +0000 UTC"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
