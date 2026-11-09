# ListCentralNetworksByTags

通过标签过滤中心网络实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-networks/filter`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --tags.[N].key
    required    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --tags.[N].values.[N]
    required    array<string>    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListCentralNetworksByTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCentralNetworksByTags/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListCentralNetworksByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  central_networks.[N]
    array<string>    中心网络。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "central_networks": [
    {
      "created_at": "2023-10-09T06:22:40.856Z",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
      "name": "name",
      "state": "AVAILABLE",
      "updated_at": "2023-10-09T06:22:40.856Z"
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "0b6ba65808f9d7277f916d44845d271c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
