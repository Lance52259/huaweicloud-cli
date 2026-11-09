# ListTagFabricWorkspaces

查询资源实例列表

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/fabric-workspace/resource-instances/filter`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --matches.[N].key
    optional    string    body    键。第一期限定为resource_name，后续扩展。
  --matches.[N].value
    optional    string    body    资源标签的值。
  --sys_tags.[N].key
    optional    string    body    键，固定值。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    系统标签的值列表。
  --tags.[N].key
    optional    string    body    资源标签的键。
  --tags.[N].values.[N]
    optional    array<string>    body    资源标签的值列表。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric ListTagFabricWorkspaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListTagFabricWorkspaces --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "tag_value"
      }
    ],
    "sys_tags": [
      {
        "key": "_sys_enterprise_project_id",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "tag_key",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": false
  },
  "path": {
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
hcloud DataArtsFabric ListTagFabricWorkspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    workspace的ID
  resources.[N].resource_detail
    object    资源详情。 资源对象，用于扩展。默认为空。
  resources.[N].resource_name
    string    workspace名称
  resources.[N].tags.[N].key
    string    键
  resources.[N].tags.[N].value
    string    值
  resources.[N].sys_tags.[N].key
    string    键，固定值。
  resources.[N].sys_tags.[N].value
    string    企业项目ID。
  total_count
    integer    资源总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {},
      "resource_id": "01049549-82cd-4b2b-9733-ddb94350c125",
      "resource_name": "resource_name",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "01049549-82cd-4b2b-9733-ddb94350c125"
        }
      ],
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
