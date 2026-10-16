# ListDrInfos

查询容灾管理列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/disaster-recovery-infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --create_at_end
    optional    integer    body    创建结束时间
  --create_at_start
    optional    integer    body    创建起始时间
  --id
    optional    string    body    容灾关系id
  --limit
    optional    integer    body    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --master_instance_id
    optional    string    body    灾备实例id
  --master_region
    optional    string    body    主实例region
  --offset
    optional    integer    body    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --order
    optional    string    body    排序方式。
    DESC，降序。
    ASC，升序。
    默认降序。
  --slave_instance_id
    optional    string    body    灾备实例id
  --slave_region
    optional    string    body    灾备实例region
  --sort_field
    optional    string    body    排序字段。
    status 容灾搭建状态。
    time 容灾搭建时间。
    master_region 主实例region。
    slave_region 灾备实例region
    默认容灾搭建时间。
  --status
    optional    string    body    容灾搭建状态
```

## 请求示例

1. 执行 `hcloud RDS ListDrInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListDrInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "create_at_end": 1,
    "create_at_start": 1,
    "id": "value",
    "limit": 1,
    "master_instance_id": "value",
    "master_region": "value",
    "offset": 1,
    "order": "value",
    "slave_instance_id": "value",
    "slave_region": "value",
    "sort_field": "value",
    "status": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListDrInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_dr_infos": [
    {
      "failed_message": "the network is disconnected",
      "id": "57160f82-e6bb-44bc-80db-0d950d4f3b40",
      "master_instance_id": "fab4e3df67c24aa0a5b41bc2bcb41918in03",
      "master_region": "region-A",
      "replica_state": "0",
      "slave_instance_id": "df50adb922ef42a495943b304f8aa551in03",
      "slave_region": " region-B",
      "status": "failed",
      "time": 1702551254685,
      "wal_receive_replay_delay_in_ms": "0",
      "wal_write_receive_delay_in_mb": "10.0",
      "wal_write_replay_delay_in_mb": "10.0"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
