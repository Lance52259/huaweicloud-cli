# ListSyncTaskStatistic

查询指定ID同步任务的接收同步请求对象数、同步成功对象数、同步失败对象数、同步跳过对象数、同步成功对象容量统计数据(目前只支持华北-北京四、华东-上海一地区)。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sync-tasks/{{sync_task_id}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sync_task_id
    required    string    path    同步任务ID。
  --data_type
    required    string    query    统计数据类型：
    多类型查询用‘,’分隔；
    REQUEST：接收同步请求对象数
    SUCCESS：同步成功对象数
    FAILURE：同步失败对象数
    SKIP：同步跳过对象数
    SIZE：同步成功对象容量(Byte)
  --end_time
    required    integer    query    查询结束时间
  --start_time
    required    integer    query    查询开始时间
```

## 请求示例

1. 执行 `hcloud OMS ListSyncTaskStatistic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS ListSyncTaskStatistic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "sync_task_id": "value"
  },
  "query": {
    "data_type": "value",
    "end_time": 1,
    "start_time": 1
  }
}
```

```bash
hcloud OMS ListSyncTaskStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sync_task_id
    string    同步任务id
  statistic_time_type
    string    统计结果时间间隔说明描述
    FIVE_MINUTES：5分钟
    ONE_HOUR：1小时
  statistic_datas.[N].data_type
    string    统计数据类型：
    REQUEST：请求对象数
    SUCCESS：成功对象数
    FAILURE：失败对象数
    SKIP：跳过对象数
    SIZE：对象容量(Byte)
  statistic_datas.[N].data.[N].time_stamp
    integer    统计时间戳
  statistic_datas.[N].data.[N].statistic_num
    integer    统计数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistic_datas": [
    {
      "data": [
        {
          "statistic_num": 1,
          "time_stamp": 1700150400000
        },
        {
          "statistic_num": 20,
          "time_stamp": 1700151000000
        },
        {
          "statistic_num": 13,
          "time_stamp": 1700151300000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700151600000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700151900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700152200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700152500000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700152800000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700153100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700153400000
        },
        {
          "statistic_num": 7,
          "time_stamp": 1700153700000
        },
        {
          "statistic_num": 13,
          "time_stamp": 1700154000000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700154300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700154600000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700154900000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700155200000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700155500000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700155800000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700156100000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700156400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700156700000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700157000000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700157300000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700157600000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700157900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700158200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700158500000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700158800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700159100000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700159400000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700159700000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700160000000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700160300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700160600000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700160900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700161200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700161500000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700161800000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700162100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700162400000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700162700000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700163000000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700163300000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700163600000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700163900000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700164200000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700164500000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700164800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700165100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700165400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700165700000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700166000000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700166300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700166600000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700166900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700167200000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700167500000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700167800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700168100000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700168400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700168700000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700169000000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700169300000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700169600000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700169900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700170200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700170500000
        },
        {
          "statistic_num": 13,
          "time_stamp": 1700170800000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700171100000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700171400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700171700000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700172000000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700172300000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700172600000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700172900000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700173200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700173500000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700173800000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700174100000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700174400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700174700000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700175000000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700175300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700175600000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700175900000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700176200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700176500000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700176800000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700177100000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700177400000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700177700000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700178000000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700178300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700178600000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700178900000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700179200000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700179500000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700179800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700180100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700180400000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700180700000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700181000000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700181300000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700181600000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700181900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700182200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700182500000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700182800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700183100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700183400000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700183700000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700184000000
        },
        {
          "statistic_num": 1,
          "time_stamp": 1700188200000
        }
      ],
      "data_type": "REQUEST"
    }
  ],
  "statistic_time_type": "FIVE_MINUTES",
  "sync_task_id": "4fb05cd2-c94e-44e4-a07f-e65a2f01ebcb"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
