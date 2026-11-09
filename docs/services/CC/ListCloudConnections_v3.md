# ListCloudConnections

查询云连接列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connections`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --description
    optional    array    query    根据描述查询，可查询多个描述。
  --enterprise_project_id
    optional    array    query    根据企业项目ID过滤列表。
  --id
    optional    array    query    根据ID查询，可查询多个ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name
    optional    array    query    根据名称查询，可查询多个名称。
  --status
    optional    array    query    根据状态过滤云连接实例列表。ACTIVE：表示状态可用。
  --type
    optional    array    query    根据类型过滤云连接实例列表。
  --used_scene
    optional    array    query    根据使用场景过滤云连接实例列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListCloudConnections/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCloudConnections/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "description": [
      "name"
    ],
    "enterprise_project_id": [
      "cb2c2ae5-cbda-476b-8243-01c09973552f"
    ],
    "id": [
      "b30ce6acbc8f02d36b43175b950b0fc3"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": [
      "name"
    ],
    "status": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "used_scene": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListCloudConnections/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  cloud_connections.[N]
    array<string>    云连接实例。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_connections": [
    {
      "admin_state_up": true,
      "bandwidth_package_number": 0,
      "created_at": "2023-09-20T08:28:28Z",
      "description": "cloud-connection description",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "XXX",
      "inter_region_bandwidth_number": 0,
      "name": "cloud-connection name",
      "network_instance_number": 0,
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2023-09-20T08:28:28Z",
      "used_scene": "vpc"
    }
  ],
  "page_info": {
    "current_count": 30,
    "previous_marker": "XXX"
  },
  "request_id": "ab44eb7776995d84a7580fe6a7bd7629"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
