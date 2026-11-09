# ListSupportedRegions

查询支持CloudPond接入的华为云区域（region）列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/regions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回信息的语言类型，默认为中文"zh-cn"
  --domain_id
    required    string    path    path中租户的账号ID
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --sort_dir
    optional    array    query    排序方向，取值范围：
    - desc：降序
    - acs：升序
  --sort_key
    optional    array    query    排序字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudPond ListSupportedRegions/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListSupportedRegions/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudPond ListSupportedRegions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  regions.[N].region_id
    string    区域ID
  regions.[N].display_name
    string    区域名称
  page_info.next_marker
    string    下一页标识。
  page_info.current_count
    integer    当前页数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 4
  },
  "regions": [
    {
      "display_name": "华东-上海一",
      "region_id": "cn-east-3"
    },
    {
      "display_name": "华北-北京四",
      "region_id": "cn-north-4"
    },
    {
      "display_name": "华北-乌兰察布一",
      "region_id": "cn-north-9"
    },
    {
      "display_name": "华南-广州",
      "region_id": "cn-south-1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
