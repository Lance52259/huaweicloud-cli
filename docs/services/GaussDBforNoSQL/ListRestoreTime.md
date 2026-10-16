# ListRestoreTime

查询实例可恢复的时间段

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/restorable-time-periods`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例Id，可以调用[5.3.3 查询实例列表和详情](x-wc://file=zh-cn_topic_0000001397299481.xml)接口获取。如果未申请实例，可以调用[5.3.1 创建实例](x-wc://file=zh-cn_topic_0000001397139461.xml)接口创建。
  --end_time
    optional    string    query    查询的可恢复时间段的结束时间点，为yyyy-mm-ddThh:mm:ssZ字符串格式，T指某个时间的开始，Z指时区偏移量。
    
    [例如北京时间偏移显示为+0800。默认值为当前查询时间。]
  --limit
    optional    integer    query    查询返回记录的数量上限值，取值范围为0~1000，默认值为1000。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录，默认值为0。
  --start_time
    optional    string    query    查询的可恢复时间段的开始时间点，为yyyy-mm-ddThh:mm:ssZ字符串格式，T指某个时间的开始，Z指时区偏移量。
    
    [例如北京时间偏移显示为+0800。默认值为当前查询时间的前一天。]
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListRestoreTime --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListRestoreTime --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListRestoreTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    实例可恢复时间段总数
  restorable_time_periods.[N].start_time
    integer    可恢复时间段的开始时间点，UNIX时间戳格式，单位是毫秒，时区是UTC。
  restorable_time_periods.[N].end_time
    integer    可恢复时间段的结束时间点， UNIX时间戳格式，单位是毫秒，时区是UTC。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "restorable_time_periods": [
    {
      "end_time": 1607731200000,
      "start_time": 1607731200000
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
