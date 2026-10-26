# ListAccessSites

查询接入点列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/access-sites`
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
  --fields.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --iec_az_code.[N]
    optional    array<string>    query    -
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --name.[N]
    optional    array<string>    query    -
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --proxy_region.[N]
    optional    array<string>    query    -
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListAccessSites --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListAccessSites --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "iec_az_code.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "offset": 1,
    "page_reverse": true,
    "proxy_region.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListAccessSites --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_sites": [
    {
      "cn_name": "贵安奥丁一",
      "created_at": "2023-03-30T07:08:52Z",
      "en_name": "CN-South-Odin",
      "id": "1529948f-b902-4669-a7f7-15892d64e162",
      "iec_az_code": null,
      "name": "cn-south-odin",
      "proxy_region": "cn-southwest-242",
      "updated_at": "2023-05-09T06:36:50Z"
    },
    {
      "cn_name": "test",
      "created_at": "2023-08-18T08:24:41Z",
      "en_name": "test",
      "id": "2d6ffa48-3904-4b40-8602-9fc943994a4e",
      "iec_az_code": "dddddadasd",
      "name": "cn-south-test",
      "proxy_region": "cn-southwest-242",
      "updated_at": "2023-08-18T08:59:10Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "1529948f-b902-4669-a7f7-15892d64e162"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
