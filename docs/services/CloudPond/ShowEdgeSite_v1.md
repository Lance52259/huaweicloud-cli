# ShowEdgeSite

查询边缘小站详情。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/edge-sites/{{site_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --site_id
    required    string    path    边缘小站ID
```

## 请求示例

```bash
hcloud CloudPond ShowEdgeSite/v1 --cli-profile=profileName --domain_id=value --site_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  edge_site
    string    边缘小站详情
  edge_site.id
    string    边缘小站ID
  edge_site.domain_id
    string    边缘小站所属账号ID
  edge_site.name
    string    边缘小站名称
  edge_site.description
    string    边缘小站描述
  edge_site.region_id
    string    边缘小站所属区域ID
  edge_site.project_id
    string    边缘小站所属项目ID
  edge_site.availability_zone_id
    string    边缘小站的可用区ID
  edge_site.status
    string    边缘小站的部署状态
  edge_site.location.name
    string    场地名称（已废弃），传入该参数不会再生效，新建站点也不会再返回该字段
  edge_site.location.zone_code
    string    场地所在地区
  edge_site.location.address
    string    部署位置
  edge_site.location.description
    string    场地描述
  edge_site.location.country
    string    场地所在国家（逐步下线，使用zone_code替代）
  edge_site.location.province
    string    场地所在省/自治区/直辖市
  edge_site.location.city
    string    场地所在市/区
  edge_site.location.district
    string    场地所在区/县
  edge_site.location.condition
    string    场地条件
  edge_site.location.condition.environment
    integer    机房环境条件
    取值范围：
      - 0：机房条件不属于上述任何一种情况
      - 1：机房使用模块化数据中心方案进行建设
      - 2：机房已通过国家级或行业级标准化认证
  edge_site.location.condition.space
    integer    机柜空间条件
    取值范围：
      - 0：暂无扩容计划，不考虑额外余量
      - 1：机柜余量相对充裕，可放置空间超过3柜
      - 2：机柜余量相对紧张，可放置空间3柜以内
  edge_site.location.condition.transport
    integer    运输条件
    取值范围：
      - 0：运输通道和机房门的高度或宽度不满足要求
      - 1：运输通道，货梯，机房门均可满足整机柜滚轮搬运
      - 2：运输通道，货梯，机房门不能支持整机柜滚轮搬运，沿途有台阶
  edge_site.location.condition.installation
    string    整柜安装评估
    取值范围：
      - UNCLEAR：不清楚是否允许整柜安装，需要评估
      - UNSUPPORT：不允许整柜安装，需将设备放入现有机柜
      - SUPPORT：可支持整柜安装，并入现有机柜组
  edge_site.enterprise_project_id
    string    边缘小站所属企业项目ID
  edge_site.created_at
    string    边缘小站创建时间
  edge_site.updated_at
    string    边缘小站更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "edge_site": {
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
      "description": "测试站点场地信息",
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
