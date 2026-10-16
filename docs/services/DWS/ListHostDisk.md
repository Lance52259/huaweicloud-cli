# ListHostDisk

查询磁盘信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/dms/disk`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    query    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --instance_id
    optional    string    query    **参数解释**：
    实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --instance_name
    optional    string    query    **参数解释**：
    实例名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    不限制。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

1. 执行 `hcloud DWS ListHostDisk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListHostDisk --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DWS ListHostDisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].instance_name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  [N].instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  [N].host_name
    string    **参数解释**：
    主机名称。
    **取值范围**：
    不涉及。
  [N].disk_name
    string    **参数解释**：
    磁盘名称。
    **取值范围**：
    不涉及。
  [N].disk_type
    string    **参数解释**：
    磁盘类型。
    **取值范围**：
    - system:：系统盘。
    - data：数据盘。
    - log：日志盘。
  [N].total
    number    **参数解释**：
    磁盘总容量(GB)。
    **取值范围**：
    不涉及。
  [N].used
    number    **参数解释**：
    磁盘已使用容量(GB)。
    **取值范围**：
    不涉及。
  [N].available
    number    **参数解释**：
    磁盘可用容量(GB)。
    **取值范围**：
    不涉及。
  [N].used_percentage
    number    **参数解释**：
    磁盘使用率(%)。
    **取值范围**：
    不涉及。
  [N].await
    number    **参数解释**：
    IO等待时间(ms)。
    **取值范围**：
    不涉及。
  [N].svctm
    number    **参数解释**：
    IO服务时间(ms)。
    **取值范围**：
    不涉及。
  [N].util
    number    **参数解释**：
    IO使用率(%)。
    **取值范围**：
    不涉及。
  [N].read_rate
    number    **参数解释**：
    磁盘读速率(KB/s)。
    **取值范围**：
    不涉及。
  [N].write_rate
    number    **参数解释**：
    磁盘写速率(KB/s)。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "available": 40.99,
    "await": 0.21,
    "disk_name": "vda",
    "disk_type": "system",
    "host_name": "host-172-16-11-62",
    "instance_id": "5a00079b-c01b-4faf-a750-8184d6c1169f",
    "instance_name": "dms-test07-dws-cn-cn-1-1",
    "read_rate": 0,
    "svctm": 0.03,
    "total": 49,
    "used": 5.64,
    "used_percentage": 11.51,
    "util": 0.01,
    "write_rate": 52.72
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
