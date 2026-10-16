# AddDesktopPoolVolumes

桌面池批量添加磁盘。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/volumes/batch-add`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --desktop_ids.[N]
    optional    array<string>    body    桌面id
  --handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --volumes.[N].id
    optional    string    body    磁盘记录ID，删除或者扩容磁盘时必选。
  --volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --volumes.[N].kms_id
    optional    string    body    kms密钥ID。
  --volumes.[N].size
    optional    integer    body    磁盘容量，单位GB，必须大于当前磁盘容量。
  --volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
```

## 请求示例

1. 执行 `hcloud Workspace AddDesktopPoolVolumes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace AddDesktopPoolVolumes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "handle_type": "value",
    "volumes": [
      {
        "id": "value",
        "iops": 1,
        "kms_id": "value",
        "size": 1,
        "throughput": 1,
        "type": "value"
      }
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace AddDesktopPoolVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    API响应基类，用于老接口200响应，对文档不呈现。
  
    object    -
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
