# ListResourcesByTag

通过标签查询资源实例列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/{{resource_type}}/resource-instances/filter`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_type
    required    string    path    资源类型，取值范围：
    - ga-accelerators：加速实例
    - ga-listeners：监听器
  --limit
    optional    integer    query    每页返回的个数。
  --offset
    optional    integer    query    偏移量。
  --matches.[N].key
    optional    string    body    匹配资源实例的属性类型。
    取值范围：
    resource_name：通过资源名称匹配
  --matches.[N].value
    optional    string    body    匹配资源实例的属性值。
  --tags.[N].key
    optional    string    body    匹配的标签键。
  --tags.[N].values.[N]
    optional    array<string>    body    匹配的标签值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA ListResourcesByTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA ListResourcesByTag --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "name"
      }
    ],
    "tags": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "resource_type": "value"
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
hcloud GA ListResourcesByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_name
    string    资源名称。
  resources.[N].tags.[N].key
    string    标签键，取值范围：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : = + - @。
    - _sys_开头属于系统标签，租户不能输入。
  resources.[N].tags.[N].value
    string    标签值，取值范围：
    - 长度0~255个字符（中文也可以输入255个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : / = + - @。
    - 资源标签值可以为空（empty or null）。
  total_count
    integer    资源总数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "c2b210b2-60c4-449d-91e2-9e9ea1dd7443",
      "resource_name": "resourceName",
      "tags": [
        {
          "key": "tagKey",
          "value": "tagValue"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
