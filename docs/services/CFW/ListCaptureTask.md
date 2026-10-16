# ListCaptureTask

查询抓包任务

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/capture-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
```

## 请求示例

1. 执行 `hcloud CFW ListCaptureTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListCaptureTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CFW ListCaptureTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    每页显示个数，范围为1-1024
  data.offset
    integer    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  data.total
    integer    抓包任务总数
  data.records.[N].capture_size
    string    抓包大小,如500kb,500mb
  data.records.[N].created_date
    string    抓包创建时间,如2024/08/31 10:17:30
  data.records.[N].dest_address
    string    目的地址
  data.records.[N].dest_address_type
    integer    目的地址类型0 ipv4，1 ipv6
  data.records.[N].dest_port
    string    目的端口
  data.records.[N].duration
    integer    抓包时长，以分钟为单位
  data.records.[N].is_deleted
    integer    是否被删除，0否 1是
  data.records.[N].max_packets
    integer    最大抓包数，以个为单位
  data.records.[N].modified_date
    string    修改日期,如2024/08/31 10:17:30
  data.records.[N].name
    string    抓包任务名称
  data.records.[N].protocol
    integer    协议类型:TCP为6，UDP为17，ICMP为1，ICMPV6为58，ANY为-1，手动类型不为空，自动类型为空
  data.records.[N].remaining_days
    integer    剩余保留天数
  data.records.[N].source_address
    string    源地址
  data.records.[N].source_address_type
    integer    源地址类型0 ipv4，1 ipv6
  data.records.[N].source_port
    string    源端口
  data.records.[N].status
    integer    抓包任务状态，如成功（1），运行中（2），已截止（4），截止中（5）
  data.records.[N].task_id
    string    抓包任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 50,
    "offset": 0,
    "records": [
      {
        "capture_size": "--",
        "created_date": "2024/06/04 11:23:50",
        "dest_address": "2.2.2.2",
        "dest_address_type": 0,
        "dest_port": "",
        "duration": 3,
        "is_deleted": 0,
        "max_packets": 100000,
        "modified_date": "2024/06/04 11:23:50",
        "name": "zhuabaotest",
        "protocol": -1,
        "remaining_days": 7,
        "source_address": "1.1.1.1",
        "source_address_type": 0,
        "source_port": "",
        "status": 2,
        "task_id": "24e6bb6d-d335-48fd-b9c7-bbaaa851d209"
      }
    ],
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
