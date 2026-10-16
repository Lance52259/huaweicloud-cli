# ListWorkOrders

分页查询业务受理单

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/work-orders`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --main_search_key
    optional    string    query    业务受理ID
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --sim_type
    optional    integer    query    SIM卡类型:3.实体卡
  --status
    optional    integer    query    业务受理状态:：1审核中、2已审核、3处理中、4已完成、5已取消、6失败、7 审核不通过
  --work_order_type
    optional    integer    query    业务受理类型：1.批量激活实体卡 2.批量转移实体卡 3.创建流量池 4.实体卡复机 5.实体卡停机 6.批量启用或复机 7.批量停用或停机 8.批量订购 9.批量退订 10.实体卡激活 11.申请断网 12.达量断网 13.机卡重绑 14.实名制信息清除 15.实体卡限速 16.批量补卡 17.批量机卡重绑 18.重启已废弃后向流量池 19.批量达量断网 20断网恢复 21取消达量断网 22批量取消达量断网 23批量拆机
```

## 请求示例

1. 执行 `hcloud GSL ListWorkOrders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListWorkOrders --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "main_search_key": "value",
    "offset": 1,
    "sim_type": 1,
    "status": 1,
    "work_order_type": 1
  }
}
```

```bash
hcloud GSL ListWorkOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页的记录数
  offset
    integer    页码，最小值是1，最大值为1000000。默认值是1.
  count
    integer    记录总数
  work_orders.[N].id
    integer    业务受理ID
  work_orders.[N].sim_type
    integer    SIM卡类型:3.实体卡
  work_orders.[N].work_order_type
    integer    业务受理类型：1.批量激活实体卡 2.批量转移实体卡 3.创建流量池 4.实体卡复机 5.实体卡停机 6.批量启用或复机 7.批量停用或停机 8.批量订购 9.批量退订 10.实体卡激活 11.申请断网 12.达量断网 13.机卡重绑 14.实名制信息清除 15.实体卡限速 16.批量补卡 17.批量机卡重绑 18.重启已废弃后向流量池 19.批量达量断网 20断网恢复 21取消达量断网 22批量取消达量断网 23批量拆机
  work_orders.[N].req_detail
    string    请求详情
  work_orders.[N].total_count
    integer    业务受理明细总数
  work_orders.[N].success_count
    integer    业务受理明细成功数
  work_orders.[N].fail_count
    integer    业务受理明细失败数
  work_orders.[N].process_count
    integer    业务受理明细处理中数
  work_orders.[N].status
    integer    业务受理状态：1审核中、2已审核、3处理中、4已完成、5已取消、6失败、7 审核不通过
  work_orders.[N].create_time
    string    创建时间
  work_orders.[N].finish_time
    string    完成时间
  work_orders.[N].fail_reason
    string    失败原因
  work_orders.[N].response
    string    响应内容
  work_orders.[N].work_order_source
    integer    业务受理单来源,1:运营人员生成,2:用户操作生成(console),3:自动化规则生成,4:后向流量池超阈值停用次月自动复机任务,5:单卡没流量停机定时任务,6:SIM卡到期自动停机定时任务,7:流量池停机定时任务,8:用户操作生成(api)
  work_orders.[N].work_order_source_desc
    string    业务受理单来源描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "limit": 10,
  "offset": 1,
  "work_orders": [
    {
      "create_time": "2023-07-29T09:50:58.000+00:00",
      "fail_count": 0,
      "finish_time": "2023-07-29T09:55:00.000+00:00",
      "id": 5388214536425984,
      "process_count": 0,
      "req_detail": "容器ID:89860484192070060448",
      "sim_type": 3,
      "status": 4,
      "success_count": 1,
      "total_count": 1,
      "work_order_source": 8,
      "work_order_source_desc": "用户操作生成(api)",
      "work_order_type": 4
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00010004",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00010003",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
