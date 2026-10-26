# ListOrderIncident

工单列表

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /osm/incidentservice/api/v1/queryincident`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --appKey
    optional    string    query    appKey
  --businessTypeId
    optional    string    query    类型
  --groupId
    optional    string    query    分组
  --incidentId
    optional    string    query    incidentId
  --incidentStatus
    optional    string    query    工单状态
  --labelIdList
    optional    array<integer>    query    标签列表
  --pageNo
    optional    integer    query    页码
  --pageSize
    optional    integer    query    分页大小
  --productCategoryId
    optional    string    query    产品分类
  --queryEndTime
    optional    string    query    查询结束时间
  --queryStartTime
    optional    string    query    查询开始时间
  --searchKey
    optional    array<string>    query    关键字
  --status
    optional    integer    query    状态
  --version
    optional    string    query    版本号
  --xCustomerId
    optional    string    query    客户id
  --xCustomerName
    optional    string    query    用户名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OSM ListOrderIncident --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListOrderIncident --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "appKey": "value",
    "businessTypeId": "value",
    "groupId": "value",
    "incidentId": "value",
    "incidentStatus": "value",
    "labelIdList": [
      "value1"
    ],
    "pageNo": 1,
    "pageSize": 1,
    "productCategoryId": "value",
    "queryEndTime": "value",
    "queryStartTime": "value",
    "searchKey": [
      "value1"
    ],
    "status": 1,
    "version": "value",
    "xCustomerId": "value",
    "xCustomerName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OSM ListOrderIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  totalCount
    integer    数据总量
  incidentInfoList.[N].incidentId
    string    工单id
  incidentInfoList.[N].type
    integer    类型
  incidentInfoList.[N].businessTypeName
    string    业务分类名称
  incidentInfoList.[N].incidentTypeName
    string    工单类型名称
  incidentInfoList.[N].customerId
    string    客户id
  incidentInfoList.[N].xcustomerId
    string    客户id
  incidentInfoList.[N].xcustomerName
    string    客户名称
  incidentInfoList.[N].dcName
    string    dc名称
  incidentInfoList.[N].simpleDescribe
    string    简单说明
  incidentInfoList.[N].status
    integer    工单状态
  incidentInfoList.[N].createTime
    string    创建时间
  incidentInfoList.[N].gray
    boolean    是否灰度
  incidentInfoList.[N].labelList.[N].labelId
    string    标签标识
  incidentInfoList.[N].labelList.[N].name
    string    标签名称
  incidentInfoList.[N].labelList.[N].color
    string    标签颜色
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "incidentInfoList": null,
  "totalCount": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
