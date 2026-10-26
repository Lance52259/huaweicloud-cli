# ListSupportRegions

全域弹性公网IP支持绑定的Region限制

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/support-regions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --access_site.[N]
    optional    array<string>    query    -
  --fields.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --instance_type.[N]
    optional    array<string>    query    -
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --public_border_group.[N]
    optional    array<string>    query    -
  --region_id.[N]
    optional    array<string>    query    -
  --remote_endpoint.[N]
    optional    array<string>    query    -
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
  --status.[N]
    optional    array<string>    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListSupportRegions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListSupportRegions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "access_site.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "instance_type.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true,
    "public_border_group.[N]": [
      "value1"
    ],
    "region_id.[N]": [
      "value1"
    ],
    "remote_endpoint.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "status.[N]": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListSupportRegions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "0eb4d1ce-c7f1-447d-85a2-dbe9c7c360a8"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a",
  "support_regions": [
    {
      "access_site": "cn-south-odin",
      "created_at": "2023-04-17T07:41:50Z",
      "id": "0eb4d1ce-c7f1-447d-85a2-dbe9c7c360a8",
      "instance_type": "IPV6-PORT",
      "public_border_group": "center",
      "region_id": "cn-southwest-242",
      "remote_endpoint": "https://eip-internal.cn-southwest-242.myhuaweicloud.com",
      "status": "active",
      "updated_at": "2023-07-08T03:22:07Z"
    },
    {
      "access_site": "cn-south-odin",
      "created_at": "2023-04-03T07:56:39Z",
      "id": "108f97b3-ab96-45bc-8c8e-1db586ed3752",
      "instance_type": "ECS",
      "public_border_group": "center",
      "region_id": "cn-southwest-242",
      "remote_endpoint": "https://eip-internal.cn-southwest-242.myhuaweicloud.com",
      "status": "active",
      "updated_at": "2023-07-08T03:22:23Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
