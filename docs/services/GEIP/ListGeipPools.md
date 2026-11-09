# ListGeipPools

查询全域弹性公网IP池列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/geip-pools`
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
  --ip_version
    optional    array    query    根据IP版本过滤
  --isp
    optional    array    query    根据运营商线路过滤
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
  --sort_dir
    optional    array    query    排序的方向，倒序或者正序
  --sort_key
    optional    array    query    按照sort_key指定的字段排序
  --status
    optional    array    query    根据池子状态过滤
  --type
    optional    array    query    - 功能说明：根据池子里存的内容过滤
    - 取值：GEIP-用于分配全域弹性公网IP单地址；GEIP_SEGMENT-用于分配全域弹性公网IP段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListGeipPools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListGeipPools --skeleton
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
    "ip_version": [
      "value1"
    ],
    "isp": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "offset": 1,
    "page_reverse": true,
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListGeipPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  geip_pools.[N].id
    string    全域弹性公网IP池的ID
  geip_pools.[N].name
    string    - 功能说明：全域弹性公网IP池名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  geip_pools.[N].en_name
    string    英文名称
  geip_pools.[N].cn_name
    string    中文名称
  geip_pools.[N].status
    string    状态
  geip_pools.[N].isp
    string    全域弹性公网IP所属线路
  geip_pools.[N].ip_version
    integer    - 功能说明：全域弹性公网IP池的版本
    - 取值范围：4、6
  geip_pools.[N].access_site
    string    接入点信息
  geip_pools.[N].type
    string    类型
  geip_pools.[N].created_at
    string    创建时间
  geip_pools.[N].updated_at
    string    更新时间
  geip_pools.[N].allowed_bandwidth_types.[N].type
    string    全域公网带宽类型名称
  geip_pools.[N].allowed_bandwidth_types.[N].cn_name
    string    中文名称
  geip_pools.[N].allowed_bandwidth_types.[N].en_name
    string    英文名称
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
  "geip_pools": [
    {
      "access_site": "cn-south-odin",
      "allowed_bandwidth_types": [
        {
          "cn_name": "标准带宽",
          "en_name": "Standard",
          "type": "standard"
        }
      ],
      "cn_name": "GEIP段页面调试IPv6池",
      "created_at": "2023-08-08T02:50:33Z",
      "en_name": "segment-v6-for-ui",
      "id": "01c2a3b2-2530-419d-88f0-b3d5e3d8f082",
      "ip_version": 6,
      "isp": "BGP",
      "name": "segment-v6-for-ui",
      "type": "GEIP_SEGMENT",
      "updated_at": "2023-08-23T10:13:30Z"
    },
    {
      "access_site": "cn-south-odin",
      "allowed_bandwidth_types": [
        {
          "cn_name": "标准带宽",
          "en_name": "Standard",
          "type": "standard"
        }
      ],
      "cn_name": "奥丁测试池",
      "created_at": "2023-04-06T03:40:46Z",
      "en_name": "cn-south-odin",
      "id": "76612916-63a0-4606-b91c-b0230f079f40",
      "ip_version": 4,
      "isp": "BGP",
      "name": "cn-south-odin",
      "type": "GEIP",
      "updated_at": "2023-12-11T14:56:10Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "01c2a3b2-2530-419d-88f0-b3d5e3d8f082"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
