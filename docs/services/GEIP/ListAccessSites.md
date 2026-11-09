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
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --id
    optional    array    query    根据资源ID过滤
  --iec_az_code
    optional    array    query    根据iec_az_code过滤
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --name
    optional    array    query    根据名称过滤
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --proxy_region
    optional    array    query    根据proxy_region过滤
  --sort_dir
    optional    array    query    排序的方向，倒序或者正序
  --sort_key
    optional    array    query    按照sort_key指定的字段排序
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
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "iec_az_code": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "offset": 1,
    "page_reverse": true,
    "proxy_region": [
      "value1"
    ],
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
hcloud GEIP ListAccessSites --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  access_sites.[N].id
    string    接入点的ID
  access_sites.[N].name
    string    - 功能说明：接入点名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  access_sites.[N].proxy_region
    string    pop站点托管的region(id)
  access_sites.[N].iec_az_code
    string    边缘站点az
  access_sites.[N].en_name
    string    英文名称
  access_sites.[N].cn_name
    string    中文名称
  access_sites.[N].created_at
    string    创建时间
  access_sites.[N].updated_at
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
