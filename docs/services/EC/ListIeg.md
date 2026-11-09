# ListIeg

查询租户智能企业网关列表

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --enterprise_project_id
    optional    array    query    企业项目id
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    marker标识，请求此marker之后的数据
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC ListIeg --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC ListIeg --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC ListIeg --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  intelligent_enterprise_gateways.[N].id
    string    智能企业网关ID
  intelligent_enterprise_gateways.[N].project_id
    string    项目ID
  intelligent_enterprise_gateways.[N].domain_id
    string    租户账号ID
  intelligent_enterprise_gateways.[N].name
    string    智能企业网关名字
  intelligent_enterprise_gateways.[N].area_id
    string    大区ID
  intelligent_enterprise_gateways.[N].equipment_type
    string    设备类型
  intelligent_enterprise_gateways.[N].high_availability
    string    高可用性
  intelligent_enterprise_gateways.[N].frozen_effect
    integer    冻结效果
  intelligent_enterprise_gateways.[N].created_at
    string    创建时间
  intelligent_enterprise_gateways.[N].updated_at
    string    更新时间
  intelligent_enterprise_gateways.[N].status
    string    状态
  intelligent_enterprise_gateways.[N].bind_ecn
    string    绑定的企业连接网络ID
  intelligent_enterprise_gateways.[N].enterprise_project_id
    string    企业项目ID
  intelligent_enterprise_gateways.[N].order_id
    string    包周期场景下购买的订单号，按需场景下为空
  intelligent_enterprise_gateways.[N].product_id
    string    包周期场景下购买的订单号，按需场景下为空
  intelligent_enterprise_gateways.[N].equipment_infos.[N].id
    string    智能企业网关设备ID
  intelligent_enterprise_gateways.[N].equipment_infos.[N].ieg_id
    string    智能企业网关ID
  intelligent_enterprise_gateways.[N].equipment_infos.[N].esn
    string    esn
  intelligent_enterprise_gateways.[N].equipment_infos.[N].name
    string    设备名字
  intelligent_enterprise_gateways.[N].equipment_infos.[N].type
    string    设备类型
  intelligent_enterprise_gateways.[N].equipment_infos.[N].ha_type
    string    高可用类型
  intelligent_enterprise_gateways.[N].equipment_infos.[N].version
    string    设备软件版本
  intelligent_enterprise_gateways.[N].equipment_infos.[N].active_at
    string    激活时间
  intelligent_enterprise_gateways.[N].equipment_infos.[N].go_live_at
    string    上线时间
  intelligent_enterprise_gateways.[N].equipment_infos.[N].start_up_at
    string    设备启动时间
  intelligent_enterprise_gateways.[N].equipment_infos.[N].cloud_access_status
    string    VPN状态
  intelligent_enterprise_gateways.[N].equipment_infos.[N].status
    string    状态
  page_info.next_marker
    string    marker标识，请求此marker之后的数据
  page_info.current_count
    integer    当前数量
  total_count
    integer    智能企业网关数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "intelligent_enterprise_gateways": [
    {
      "area_id": "china",
      "bind_ecn": "49353b6e-4d38-4768-92c9-22ee3f7d2e12",
      "created_at": "2023-07-17T07:47:35.681Z",
      "domain_id": "b3c2764feb9645b395cdf899169f86fc",
      "enterprise_project_id": "0",
      "equipment_infos": [
        {
          "active_at": "2023-07-26T03:48:59.714Z",
          "cloud_access_status": "UNBIND",
          "esn": "21500104832SMB507357",
          "go_live_at": null,
          "ha_type": "Active",
          "id": "d7cca0e6-6203-41d7-abc6-b92ee043f18b",
          "ieg_id": "88eb2dc8-4997-448a-bf8c-45df1b3e3e59",
          "name": "equipment-0afe",
          "start_up_at": "2022-12-20T11:46:34Z",
          "status": "ACTIVATED",
          "type": "standard",
          "version": "test-version"
        }
      ],
      "equipment_type": "standard",
      "frozen_effect": 0,
      "high_availability": "single",
      "id": "88eb2dc8-4997-448a-bf8c-45df1b3e3e59",
      "name": "ieg-5c1a",
      "order_id": "CS2307171547SZKKG",
      "product_id": "OFFI862240918276292608",
      "project_id": "4719047425034edc848b98781092d16c",
      "status": "ONLINE",
      "updated_at": "2023-07-17T07:47:35.681Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "2023-06-15T06:17:04.653Z"
  },
  "total_count": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
