# AddVolumes

批量增加桌面磁盘。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/volumes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_volumes.[N].desktop_id
    optional    string    body    桌面Id。
  --desktop_volumes.[N].volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --desktop_volumes.[N].volumes.[N].kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --desktop_volumes.[N].volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --desktop_volumes.[N].volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --desktop_volumes.[N].volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
```

## 请求示例

1. 执行 `hcloud Workspace AddVolumes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace AddVolumes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_volumes": [
      {
        "desktop_id": "value",
        "volumes": [
          {
            "iops": 1,
            "kms_id": "value",
            "size": 1,
            "throughput": 1,
            "type": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace AddVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    增加磁盘任务ID。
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
