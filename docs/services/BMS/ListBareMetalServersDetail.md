# ListBareMetalServersDetail

用户根据设置的请求条件筛选裸金属服务器，并获取裸金属服务器的详细信息。

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/baremetalservers/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --detail
    optional    string    query    查询裸金属服务器结果的详细级别，级别越高，查询到的裸金属服务器信息越多，默认为4。可使用的级别为 1，2，3，4
  --flavor
    optional    string    query    裸金属服务器规格ID
  --limit
    optional    integer    query    每页返回裸金属服务器的条数，默认值是25，最大值为1000。limit为每页返回裸金属服务器详情的条数
  --name
    optional    string    query    裸金属服务器名称
  --offset
    optional    integer    query    此接口为分页查询接口，offset为查询页码（起始页码为1），返回值包括总条数和裸金属服务器详情列表。传入offset：按limit值分页（limit默认为1000），返回第offset页裸金属服务器详情列表和总条数，总条数最大值为limit，不足按实际情况返回。不传入offset，传入limit：返回裸金属服务器详情列表和总条数，总条数最大值为limit，不足按实际情况返回。不传入offset，不传入limit：按25条分页，返回第1页裸金属服务器详情列表，总条数最大值为25，不足按实际情况返回。
  --status
    optional    string    query    裸金属服务器状态,只有管理员可以使用DELETED状态过滤查询已经删除的裸金属服务器。取值范围：ACTIVE、BUILD、ERROR、HARD_REBOOT、REBOOT、REBUILD、SHUTOFF
```

## 请求示例

1. 执行 `hcloud BMS ListBareMetalServersDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BMS ListBareMetalServersDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "detail": "value",
    "flavor": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud BMS ListBareMetalServersDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  servers.[N].id
    string    裸金属服务器ID，格式为UUID
  servers.[N].user_id
    string    创建裸金属服务器的用户ID，格式为UUID。
  servers.[N].name
    string    裸金属服务器名称
  servers.[N].created
    string    裸金属服务器创建时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T03:30:52Z
  servers.[N].updated
    string    裸金属服务器更新时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T04:30:52Z
  servers.[N].tenant_id
    string    裸金属服务器所属租户ID，格式为UUID。该参数和project_id表示相同的概念。
  servers.[N].flavor.id
    string    裸金属服务器规格ID
  servers.[N].flavor.name
    string    裸金属服务器规格名称
  servers.[N].flavor.disk
    integer    该裸金属服务器规格对应要求系统盘大小，0为不限制。
  servers.[N].flavor.vcpus
    integer    该裸金属服务器规格对应的CPU核数
  servers.[N].flavor.ram
    integer    该裸金属服务器规格对应的内存大小，单位为MB
  servers.[N].flavor.gpus.[N].name
    string    GPU设备名称。
  servers.[N].flavor.gpus.[N].count
    integer    GPU设备数量。
  servers.[N].flavor.gpus.[N].memory_mb
    integer    GPU设备的内存，单位为MB。
  servers.[N].flavor.asic_accelerators.[N].name
    string    ASIC设备名称。
  servers.[N].flavor.asic_accelerators.[N].count
    integer    ASIC设备数量。
  servers.[N].flavor.asic_accelerators.[N].memory_mb
    integer    ASIC设备的内存，单位为MB。
  servers.[N].status
    string    裸金属服务器当前状态信息。
    
    取值范围：
    
    ACTIVE：运行中/正在关机/删除中
    BUILD：创建中
    ERROR：故障
    HARD_REBOOT：强制重启中
    REBOOT：重启中
    DELETED：实例已被正常删除
    SHUTOFF：关机/正在开机/删除中/重建中/重装操作系统中/重装操作系统失败/冻结
  servers.[N].task_state
    string    扩展属性，裸金属服务器当前的任务状态。例如：rebooting：重启中reboot_started：普通重启reboot_started_hard：强制重启powering-off：关机中powering-on：开机中rebuilding：重建中scheduling：调度中deleting：删除中
  servers.[N].vm_state
    string    扩展属性，裸金属服务器的稳定状态。例如：active：运行中shutoff：关机reboot：重启
  servers.[N].availability_zone
    string    扩展属性，裸金属服务器所在可用分区名称。
  servers.[N].fault.message
    string    故障信息
  servers.[N].fault.code
    integer    故障code
  servers.[N].fault.details
    string    故障详情
  servers.[N].fault.created
    string    故障时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T03:30:52Z
  servers.[N].in_recycle_bin
    boolean    裸机是否在回收站中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "servers": [
    {
      "created": "2018-09-06T09:29:27Z",
      "flavor": {
        "asic_accelerators": [],
        "disk": "9309",
        "gpus": [],
        "id": "physical.s1.medium.ondemand",
        "name": "physical.s1.medium.ondemand",
        "ram": "193047",
        "vcpus": "32"
      },
      "id": "b544be62-1b3b-4982-ad98-572b002ac23b",
      "in_recycle_bin": false,
      "name": "bms-test1",
      "spod_id": null,
      "status": "ACTIVE",
      "tenant_id": "bbf1946d374b44a0a2a95533562ba954",
      "updated": "2018-09-10T01:20:58Z",
      "user_id": "0c50494c5816425eb05c40b5e81ab65a",
      "vm_state": "active"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
