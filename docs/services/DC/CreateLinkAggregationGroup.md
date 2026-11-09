# CreateLinkAggregationGroup

创建链路聚合组实例，在创建之前需要申请物理连接资源

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/link-aggregation-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --link_aggregation_group.admin_state_up
    optional    boolean    body    链路聚合组的管理状态
  --link_aggregation_group.description
    optional    string    body    链路聚合组的描述信息
  --link_aggregation_group.direct_connect_ids.[N]
    optional    array<string>    body    添加到链路聚合组物理连接的ID列表
  --link_aggregation_group.enterprise_project_id
    optional    string    body    链路聚合组归属的企业项目ID
  --link_aggregation_group.ies_id
    optional    string    body    链路聚合组归属的CloudPond站点的ID，非CloudPond站点ID不指定该参数
  --link_aggregation_group.min_up_num
    optional    integer    body    链路聚合组的活动的链路数的下限阈值，当前活动物理连接链路数目小于下限阈值时，链路聚合组的状态转为Down
  --link_aggregation_group.name
    optional    string    body    链路聚合组的名字
  --link_aggregation_group.region_id
    optional    string    body    链路聚合组归属的区域ID
  --link_aggregation_group.tags.[N].key
    optional    string    body    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --link_aggregation_group.tags.[N].value
    optional    string    body    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  --link_aggregation_group.tenant_id
    optional    string    body    归属的租户的项目ID
  --link_aggregation_group.work_mode
    optional    string    body    链路聚合组的协商模式,如果选择Manual，则对端需配置为手工负载模式，如果选择Static，两端通过LACP协议协商
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC CreateLinkAggregationGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreateLinkAggregationGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "link_aggregation_group": {
      "admin_state_up": true,
      "description": "string",
      "direct_connect_ids": [
        {}
      ],
      "enterprise_project_id": "string",
      "ies_id": "string",
      "min_up_num": 0,
      "name": "string",
      "region_id": "string",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "tenant_id": "string",
      "work_mode": "Manual"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC CreateLinkAggregationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID
  link_aggregation_group.id
    string    链路聚合组的ID
  link_aggregation_group.tenant_id
    string    归属的租户的项目ID
  link_aggregation_group.name
    string    链路聚合组的名字
  link_aggregation_group.description
    string    链路聚合组的描述信息
  link_aggregation_group.work_mode
    string    链路聚合组的协商模式,手工模式和LACP模式
  link_aggregation_group.min_up_num
    integer    链路聚合组的活动的链路数的下限阈值，当前活动物理连接链路数目小于下限阈值时，链路聚合组的状态转为Down
  link_aggregation_group.device_id
    string    链路聚合组归属的设备ID
  link_aggregation_group.status
    string    链路聚合组的状态
  link_aggregation_group.admin_state_up
    boolean    链路聚合组的管理状态
  link_aggregation_group.enterprise_project_id
    string    链路聚合组归属的企业项目ID
  link_aggregation_group.apply_time
    string    链路聚合组申请时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  link_aggregation_group.create_time
    string    链路聚合组创建时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  link_aggregation_group.delete_time
    string    链路聚合组删除时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  link_aggregation_group.public_border_group
    string    链路聚合组归属的可用区对应的边界组(public border group)
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "link_aggregation_group": {
    "admin_state_up": null,
    "apply_time": "2023-06-14T07:29:25.000Z",
    "create_time": "2023-06-14T07:29:25.000Z",
    "description": "to idc1",
    "device_id": "26.151.63.100",
    "enterprise_project_id": 0,
    "id": "a7c5ce8a-62a8-433e-94af-d1894effce59",
    "min_up_num": 1,
    "name": "Lag01-02",
    "public_border_group": null,
    "status": "DOWN",
    "tenant_id": "ed28c294165741faaeccab26913122a1",
    "work_mode": "Static"
  },
  "request_id": "9a4f4dfc4fb2fc101e65bba07d908535"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
