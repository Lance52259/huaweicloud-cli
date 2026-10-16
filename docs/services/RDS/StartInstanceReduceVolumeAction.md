# StartInstanceReduceVolumeAction

数据库实例的磁盘空间缩容。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 08 /v3/{{project_id}}/instances/{{instance_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --reduce_volume.is_delay
    required    boolean    body    是否定时变更。
    - true，为定时在运维时间窗做变更。
    - false，为立即变更，默认该方式。
  --reduce_volume.size
    required    integer    body    缩容后实例磁盘的目标大小。每次缩容至少缩小10GB；目标大小必须为10的整数倍。
    为确保实例的正常使用，根据当前磁盘的使用量情况存在磁盘容量下限，当此参数小于磁盘容量下限时，缩容会下发失败，此时请适当调大此参数。
  --reduce_volume.iops
    optional    integer    body    该参数只有磁盘类型为Flexible SSD（GPSSD2）和极速型SSDV2（ESSD2）的磁盘必填。
    对于Flexible SSD类型的磁盘，IOPS值配置的范围为3000~128000，具体可配置值受磁盘大小限制，需要小于等于500*磁盘容量。
    对于极速型SSDV2类型的磁盘，IOPS值配置的范围为100~256000，具体可配置值受磁盘大小限制，需要小于等于1000*磁盘容量。
  --reduce_volume.throughput
    optional    integer    body    该参数只有磁盘类型为Flexible SSD（GPSSD2）的磁盘必填。
    对于Flexible SSD类型的磁盘，throughput值配置的范围为125~1000 MiB/s，具体可配置值受IOPS大小限制，需要小于等于IOPS/4。
```

## 请求示例

1. 执行 `hcloud RDS StartInstanceReduceVolumeAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS StartInstanceReduceVolumeAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "reduce_volume": {
      "iops": 1,
      "is_delay": true,
      "size": 1,
      "throughput": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS StartInstanceReduceVolumeAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
