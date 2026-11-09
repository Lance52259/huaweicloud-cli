# ListEdgeSites

查询边缘小站列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/edge-sites`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --availability_zone_id
    optional    array    query    根据边缘可用区ID查询
  --enterprise_project_id
    optional    array    query    企业项目ID。可以使用该字段过滤某个企业项目下的边缘小站。
    最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    若需要查询当前用户所有企业项目绑定的边缘小站，请传参all_granted_eps。
    不传则查询全部。
  --id
    optional    array    query    根据边缘小站ID查询，支持排序
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --name
    optional    array    query    根据边缘小站名称查询（精确），支持排序
  --sort_dir
    optional    array    query    排序方向，取值范围：
    - desc：降序
    - acs：升序
  --sort_key
    optional    array    query    排序字段
  --status
    optional    array    query    根据边缘小站部署状态查询
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudPond ListEdgeSites/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListEdgeSites/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "availability_zone_id": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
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
hcloud CloudPond ListEdgeSites/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  edge_sites.[N].id
    string    边缘小站ID
  edge_sites.[N].domain_id
    string    边缘小站所属账号ID
  edge_sites.[N].name
    string    边缘小站名称
  edge_sites.[N].description
    string    边缘小站描述
  edge_sites.[N].region_id
    string    边缘小站所属区域ID
  edge_sites.[N].project_id
    string    边缘小站所属项目ID
  edge_sites.[N].availability_zone_id
    string    边缘小站的可用区ID
  edge_sites.[N].status
    string    边缘小站的部署状态
  edge_sites.[N].location.name
    string    场地名称（已废弃），传入该参数不会再生效，新建站点也不会再返回该字段
  edge_sites.[N].location.zone_code
    string    场地所在地区
  edge_sites.[N].location.address
    string    部署位置
  edge_sites.[N].location.description
    string    场地描述
  edge_sites.[N].location.country
    string    场地所在国家（逐步下线，使用zone_code替代）
  edge_sites.[N].location.province
    string    场地所在省/自治区/直辖市
  edge_sites.[N].location.city
    string    场地所在市/区
  edge_sites.[N].location.district
    string    场地所在区/县
  edge_sites.[N].location.condition
    string    场地条件
  edge_sites.[N].location.condition.environment
    integer    机房环境条件
    取值范围：
      - 0：机房条件不属于上述任何一种情况
      - 1：机房使用模块化数据中心方案进行建设
      - 2：机房已通过国家级或行业级标准化认证
  edge_sites.[N].location.condition.space
    integer    机柜空间条件
    取值范围：
      - 0：暂无扩容计划，不考虑额外余量
      - 1：机柜余量相对充裕，可放置空间超过3柜
      - 2：机柜余量相对紧张，可放置空间3柜以内
  edge_sites.[N].location.condition.transport
    integer    运输条件
    取值范围：
      - 0：运输通道和机房门的高度或宽度不满足要求
      - 1：运输通道，货梯，机房门均可满足整机柜滚轮搬运
      - 2：运输通道，货梯，机房门不能支持整机柜滚轮搬运，沿途有台阶
  edge_sites.[N].location.condition.installation
    string    整柜安装评估
    取值范围：
      - UNCLEAR：不清楚是否允许整柜安装，需要评估
      - UNSUPPORT：不允许整柜安装，需将设备放入现有机柜
      - SUPPORT：可支持整柜安装，并入现有机柜组
  edge_sites.[N].enterprise_project_id
    string    边缘小站所属企业项目ID
  edge_sites.[N].created_at
    string    边缘小站创建时间
  edge_sites.[N].updated_at
    string    边缘小站更新时间
  page_info.next_marker
    string    下一页标识。
  page_info.current_count
    integer    当前页数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "edge_sites": [
    {
      "availability_zone_id": null,
      "created_at": "2022-04-15T07:59:20.641Z",
      "description": "测试站点：位于安徽",
      "domain_id": "2b76febbe5d34eac85d26435c1f15809",
      "id": "cc89b1e5-521d-4a85-be83-e6f7217fc63e",
      "location": {
        "address": "安徽省 合肥市 瑶海区",
        "city": "合肥市",
        "condition": {
          "environment": 0,
          "installation": "SUPPORT",
          "space": 0,
          "transport": 0
        },
        "description": "站点场地信息",
        "district": "瑶海区",
        "province": "安徽省",
        "zone_code": "CN"
      },
      "name": "测试站点",
      "project_id": "060576838600d5762f2dc000470eb164",
      "region_id": "cn-north-4",
      "status": "initial",
      "updated_at": null
    }
  ],
  "page_info": {
    "current_count": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
