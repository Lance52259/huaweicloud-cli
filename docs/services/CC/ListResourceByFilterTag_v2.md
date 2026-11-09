# ListResourceByFilterTag

查询资源实例。此API为历史API，请优先使用《通过标签过滤云连接实例》、《通过标签过滤带宽包实例》。

- 云服务：CC（CC）
- 接口版本：v2
- 请求方式：`POST /v3/{{domain_id}}/ccaas/{{resource_type}}/resource-instances/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID。
  --resource_type
    required    string    path    资源类型:
    - cloud-connection: 云连接
    - bandwidth-package: 带宽包
  --action
    optional    string    body    动作。|- filter：过滤。 count：查询总条数。
  --limit
    optional    integer    body    查询结果数量限制
  --matches.[N].key
    optional    string    body    键
  --matches.[N].value
    optional    string    body    值
  --offset
    optional    integer    body    查询结果偏移
  --tags.[N].key
    optional    string    body    键
  --tags.[N].values.[N]
    optional    array<string>    body    相同键的值列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListResourceByFilterTag/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListResourceByFilterTag/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "filter",
    "limit": 0,
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "offset": 0,
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListResourceByFilterTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_name
    string    资源名称
  resources.[N].resource_detail
    string    资源详情
  resources.[N].tags.[N].key
    string    键
  resources.[N].tags.[N].value
    string    值
  request_id
    string    请求ID。
  total_count
    integer    符合过滤条件的资源总数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "XXX",
  "resources": [
    {
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
