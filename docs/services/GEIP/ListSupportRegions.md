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
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --access_site
    optional    array    query    根据接入点过滤
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --id
    optional    array    query    根据资源ID过滤
  --instance_type
    optional    array    query    根据实例类型过滤
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --public_border_group
    optional    array    query    根据边缘信息过滤，中心站点or边缘站点
  --region_id
    optional    array    query    根据region_id过滤
  --remote_endpoint
    optional    array    query    根据远端的地址过滤
  --sort_dir
    optional    array    query    排序的方向，倒序或者正序
  --sort_key
    optional    array    query    按照sort_key指定的字段排序
  --status
    optional    array    query    根据资源状态过滤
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
    "access_site": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "instance_type": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true,
    "public_border_group": [
      "value1"
    ],
    "region_id": [
      "value1"
    ],
    "remote_endpoint": [
      "value1"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "status": [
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

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  support_regions.[N].id
    string    域弹性公网IP支持绑定的Region限制的ID
  support_regions.[N].instance_type
    string    支持绑定的实例类型
  support_regions.[N].access_site
    string    接入点信息
  support_regions.[N].region_id
    string    region_id
  support_regions.[N].public_border_group
    string    - 功能说明：表示中心站点资源或者边缘站点资源
    - 取值范围：center、边缘站点名称
  support_regions.[N].remote_endpoint
    string    remote_endpoint
  support_regions.[N].status
    string    状态
  support_regions.[N].created_at
    string    创建时间
  support_regions.[N].updated_at
    string    更新时间
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
```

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
