# ShowFactorySupplementData

查询补数据实例列表，支持分页查询。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/supplement-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间ID
  --end_date
    optional    string    query    查询作业的结束日期 13位时间戳
  --name
    optional    string    query    补数据名称
  --page
    optional    string    query    分页列表的起始页，默认值为0。取值范围大于等于0。
  --size
    optional    string    query    分页返回结果，指定每页最大记录数。默认值：10
  --sort
    optional    string    query    排序字段:desc：创建时间按照降序展示asc ：创建时间按照升序展示默认值：desc
  --start_date
    optional    string    query    查询作业的开始日期 13位时间戳
  --status
    optional    string    query    实例状态：SUCCESS：成功RUNNING ：运行中CANCLE：取消
  --user_name
    optional    string    query    用户名
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowFactorySupplementData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowFactorySupplementData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_date": "value",
    "name": "value",
    "page": "value",
    "size": "value",
    "sort": "value",
    "start_date": "value",
    "status": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowFactorySupplementData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    success
  rows.[N].end_date
    integer    作业的开始日期 13位时间戳
  rows.[N].job_list.[N]
    array<string>    补数据作业名称，可能有依赖的作业，故会有多个作业的情况。
  rows.[N].name
    string    补数据名称
  rows.[N].parallel
    integer    并行周期数，取值范围[1,5]
  rows.[N].start_date
    integer    作业的结束日期 13位时间戳
  rows.[N].status
    string    实例状态：SUCCESS：成功RUNNING ：运行中CANCLE：取消
  rows.[N].submitted_date
    integer    作业提交时间，13位时间戳
  rows.[N].supplement_data_instance_time.days.[N]
    array<string>    支持离散的天
  rows.[N].supplement_data_instance_time.time_of_day
    string    一天中的时间段
  rows.[N].supplement_data_run_time.time_of_day
    string    每天的可补数据时间段，如：每天的10点15分到23点30分，表示：10:15-23:30
  rows.[N].supplement_data_run_time.day_of_week
    string    每周的星期几可以补数据，如：每周一，周三的每天10点15分到23点30分
  rows.[N].supplement_data_run_time.day_of_month
    string    每个月的哪几天可以补数据，如每月1号，3号，表示：1,3
  rows.[N].type
    integer    触发补数据的类型，取值范围[0, 1]。0代表作业监控界面触发的补数据，1代表恢复动作触发的补数据
  rows.[N].user_name
    string    用户名称
  success
    boolean    查询是否成功，取值为true或者false
  total
    integer    补数据实例数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "msg": "success",
  "rows": [
    "string"
  ],
  "success": true,
  "total": 17
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
