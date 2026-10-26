# ListGlobalEipSegments

查询全域弹性公网IP段列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eip-segments`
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
  --associate_instance.instance_id.[N]
    optional    array<string>    query    -
  --associate_instance.instance_site.[N]
    optional    array<string>    query    -
  --associate_instance.instance_type.[N]
    optional    array<string>    query    -
  --associate_instance.project_id.[N]
    optional    array<string>    query    -
  --associate_instance.public_border_group.[N]
    optional    array<string>    query    -
  --associate_instance.region.[N]
    optional    array<string>    query    -
  --associate_instance.service_id.[N]
    optional    array<string>    query    -
  --associate_instance.service_type.[N]
    optional    array<string>    query    -
  --cidr.[N]
    optional    array<string>    query    -
  --cidr_v6.[N]
    optional    array<string>    query    -
  --enterprise_project_id.[N]
    optional    array<string>    query    -
  --fields.[N]
    optional    array<string>    query    -
  --freezen.[N]
    optional    array<boolean>    query    -
  --geip_pool_name.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --internet_bandwidth_id.[N]
    optional    array<string>    query    -
  --internet_bandwidth_is_null.[N]
    optional    array<boolean>    query    -
  --ip_version.[N]
    optional    array<integer>    query    -
  --isp.[N]
    optional    array<string>    query    -
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --name.[N]
    optional    array<string>    query    -
  --name_like
    optional    string    query    -
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
  --status.[N]
    optional    array<string>    query    -
  --tags.[N]
    optional    array<string>    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListGlobalEipSegments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListGlobalEipSegments --skeleton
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
    "associate_instance.instance_id.[N]": [
      "value1"
    ],
    "associate_instance.instance_site.[N]": [
      "value1"
    ],
    "associate_instance.instance_type.[N]": [
      "value1"
    ],
    "associate_instance.project_id.[N]": [
      "value1"
    ],
    "associate_instance.public_border_group.[N]": [
      "value1"
    ],
    "associate_instance.region.[N]": [
      "value1"
    ],
    "associate_instance.service_id.[N]": [
      "value1"
    ],
    "associate_instance.service_type.[N]": [
      "value1"
    ],
    "cidr.[N]": [
      "value1"
    ],
    "cidr_v6.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "freezen.[N]": [
      "value1"
    ],
    "geip_pool_name.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "internet_bandwidth_id.[N]": [
      "value1"
    ],
    "internet_bandwidth_is_null.[N]": [
      "value1"
    ],
    "ip_version.[N]": [
      "value1"
    ],
    "isp.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "name_like": "value",
    "offset": 1,
    "page_reverse": true,
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "status.[N]": [
      "value1"
    ],
    "tags.[N]": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListGlobalEipSegments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip_segments": [
    {
      "access_site": "cn-south-odin",
      "associate_instance": null,
      "cidr": "215.255.202.192/26",
      "cidr_v6": null,
      "created_at": "2023-12-12T11:41:49Z",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "freezen": false,
      "freezen_info": null,
      "geip_pool_name": "test_dc_segment",
      "id": "cc3da1f6-fa84-4161-98f9-89e2563dff27",
      "internet_bandwidth": {
        "id": "1975a0b2-faee-48f5-a0f3-fe1c5586efec",
        "size": 100
      },
      "ip_version": 4,
      "is_pre_paid": false,
      "isp": "BGP",
      "name": "geip-48bb",
      "status": "idle",
      "tags": [],
      "updated_at": "2023-12-12T11:41:50Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "cc3da1f6-fa84-4161-98f9-89e2563dff27"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
