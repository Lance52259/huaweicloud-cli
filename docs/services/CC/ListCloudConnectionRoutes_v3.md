# ListCloudConnectionRoutes

查询云连接路由条目列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connection-routes`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --cloud_connection_id
    optional    array    query    根据云连接的ID过滤列表。
  --id
    optional    string    query    根据id查询。
  --instance_id
    optional    array    query    根据网络实例ID过滤云连接路由条目列表。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --region_id
    optional    string    query    根据Region ID过滤云连接路由条目列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListCloudConnectionRoutes/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCloudConnectionRoutes/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "cloud_connection_id": [
      "b3983675-4c10-46b0-b451-ab2280b025d5"
    ],
    "id": "value",
    "instance_id": [
      "value1"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "region_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListCloudConnectionRoutes/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  cloud_connection_routes.[N]
    array<string>    云连接路由实例。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_connection_routes": [
    {
      "cloud_connection_id": "XXX",
      "destination": "192.168.1.0/24",
      "domain_id": "XXX",
      "id": "XXX",
      "instance_id": "XXX",
      "project_id": "XXX",
      "region_id": "region-abc",
      "type": "vpc"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "XXX"
  },
  "request_id": "844d75196c487081d2a32187ea9d3757"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
