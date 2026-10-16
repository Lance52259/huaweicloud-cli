# BatchModifyQosVolumes

批量修改磁盘QOS。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/volumes/batch-modify-qos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qos.iops
    required    integer    body    iops，磁盘每秒进行读写的操作次数。
  --qos.throughput
    required    integer    body    吞吐量，磁盘每秒成功传送的数据量，即读取和写入的数据量，单位是MiB/s。
  --volume_ids.[N]
    required    array<string>    body    修改QOS磁盘ids。
```

## 请求示例

1. 执行 `hcloud Workspace BatchModifyQosVolumes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchModifyQosVolumes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "qos": {
      "iops": 1,
      "throughput": 1
    },
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchModifyQosVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "1792d3eb-35c6-4e99-8381-abfc8e02126b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
